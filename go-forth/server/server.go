package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"github.com/cuber-it/uc-forth/go-forth/forth"
)

// Server wraps the Forth VM with HTTP endpoints
type Server struct {
	vm       *forth.VM
	sessions *forth.SessionManager
	mux      *http.ServeMux
	webFS    fs.FS
	hub      *Hub
}

// EvalRequest is the JSON body for /eval
type EvalRequest struct {
	Code      string `json:"code"`
	SessionID string `json:"session_id,omitempty"`
}

// EvalResponse is the JSON response from /eval
type EvalResponse struct {
	Output string `json:"output"`
	Stack  []int  `json:"stack"`
	OK     bool   `json:"ok"`
}

// DefineRequest is the JSON body for /define
type DefineRequest struct {
	Name        string   `json:"name"`
	Code        string   `json:"code"`
	Stack       string   `json:"stack,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Author      string   `json:"author,omitempty"`
}

// New creates a new server
func New(vm *forth.VM, webFS embed.FS) *Server {
	srv := &Server{
		vm:       vm,
		sessions: forth.NewSessionManager(vm),
		mux:      http.NewServeMux(),
		hub:      NewHub(),
	}

	// Try to get the web subdirectory
	subFS, err := fs.Sub(webFS, "web")
	if err == nil {
		srv.webFS = subFS
	}

	srv.registerRoutes()
	return srv
}

func (srv *Server) registerRoutes() {
	// API routes
	srv.mux.HandleFunc("POST /api/eval", srv.handleEval)
	srv.mux.HandleFunc("GET /api/words", srv.handleWords)
	srv.mux.HandleFunc("GET /api/word/{name}", srv.handleWordInfo)
	srv.mux.HandleFunc("POST /api/define", srv.handleDefine)
	srv.mux.HandleFunc("GET /api/catalog", srv.handleCatalogDump)
	srv.mux.HandleFunc("POST /api/catalog/load", srv.handleCatalogLoad)
	srv.mux.HandleFunc("GET /api/stack", srv.handleStack)
	srv.mux.HandleFunc("POST /api/reset", srv.handleReset)
	srv.mux.HandleFunc("PUT /api/word/{name}/meta", srv.handleWordMeta)
	srv.mux.HandleFunc("GET /api/word/{name}/history", srv.handleWordHistory)
	srv.mux.HandleFunc("GET /api/events", srv.handleSSE)

	// Debug
	srv.mux.HandleFunc("POST /api/verbose", srv.handleVerbose)
	srv.mux.HandleFunc("GET /api/verbose", srv.handleVerboseGet)

	// Session management
	srv.mux.HandleFunc("POST /api/session", srv.handleSessionCreate)
	srv.mux.HandleFunc("GET /api/sessions", srv.handleSessionList)
	srv.mux.HandleFunc("DELETE /api/session/{id}", srv.handleSessionDelete)
	srv.mux.HandleFunc("GET /api/session/{id}/stack", srv.handleSessionStack)

	// Web GUI
	if srv.webFS != nil {
		srv.mux.Handle("GET /", http.FileServer(http.FS(srv.webFS)))
	}
}

func (srv *Server) handleEval(w http.ResponseWriter, r *http.Request) {
	var req EvalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	var output string
	var stack []int

	if req.SessionID != "" {
		session := srv.sessions.GetSession(req.SessionID)
		if session == nil {
			httpError(w, fmt.Sprintf("session not found: %s", req.SessionID), http.StatusNotFound)
			return
		}
		output = srv.vm.EvalInSession(session, req.Code)
		stack = make([]int, len(session.Stack))
		copy(stack, session.Stack)
	} else {
		output = srv.vm.Eval(req.Code)
		stack = srv.vm.StackContents()
	}

	resp := EvalResponse{
		Output: output,
		Stack:  stack,
		OK:     !strings.HasPrefix(output, "Error:"),
	}
	respondJSON(w, resp)

	// Broadcast stack update via SSE
	srv.hub.Broadcast("stack", map[string]interface{}{
		"stack": stack,
		"depth": len(stack),
	})
}

func (srv *Server) handleWords(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")

	if tag != "" {
		entries := srv.vm.SearchByTag(tag)
		respondJSON(w, entries)
		return
	}

	words := srv.vm.WordList()
	respondJSON(w, map[string]interface{}{
		"words": words,
		"count": len(words),
	})
}

func (srv *Server) handleWordInfo(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		httpError(w, "name required", http.StatusBadRequest)
		return
	}

	entry := srv.vm.GetCatalogEntry(name)
	word := srv.vm.FindWord(strings.ToUpper(name))

	if word == nil && entry == nil {
		httpError(w, fmt.Sprintf("word '%s' not found", name), http.StatusNotFound)
		return
	}

	result := map[string]interface{}{
		"name":   strings.ToUpper(name),
		"exists": word != nil,
	}

	if word != nil {
		switch word.Type {
		case forth.Primitive:
			result["type"] = "primitive"
		case forth.Compiled:
			result["type"] = "compiled"
		case forth.Variable:
			result["type"] = "variable"
		case forth.Constant:
			result["type"] = "constant"
		}
	}

	if entry != nil {
		result["catalog"] = entry
	}

	respondJSON(w, result)
}

func (srv *Server) handleDefine(w http.ResponseWriter, r *http.Request) {
	var req DefineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// If code is provided, eval it to define the word
	var output string
	if req.Code != "" {
		output = srv.vm.Eval(req.Code)
		if strings.HasPrefix(output, "Error:") {
			httpError(w, output, http.StatusBadRequest)
			return
		}
	}

	// Create or update catalog entry (works with or without code)
	if req.Name != "" {
		entry := &forth.CatalogEntry{
			Name:        strings.ToUpper(req.Name),
			Code:        req.Code,
			Stack:       req.Stack,
			Description: req.Description,
			Tags:        req.Tags,
			Author:      req.Author,
		}
		srv.vm.SetCatalogEntry(entry)
	}

	respondJSON(w, map[string]interface{}{
		"ok":     true,
		"output": output,
	})

	// Broadcast dictionary update via SSE
	srv.hub.Broadcast("words", map[string]interface{}{
		"defined": req.Name,
	})
}

func (srv *Server) handleCatalogDump(w http.ResponseWriter, r *http.Request) {
	data, err := srv.vm.CatalogDump()
	if err != nil {
		httpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (srv *Server) handleCatalogLoad(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		httpError(w, "could not read body", http.StatusBadRequest)
		return
	}

	if err := srv.vm.CatalogLoad(data); err != nil {
		httpError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, map[string]interface{}{
		"ok":      true,
		"message": "catalog loaded",
	})
}

func (srv *Server) handleStack(w http.ResponseWriter, r *http.Request) {
	stack := srv.vm.StackContents()
	respondJSON(w, map[string]interface{}{
		"stack": stack,
		"depth": len(stack),
	})
}

func (srv *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	srv.vm.Stack = srv.vm.Stack[:0]
	respondJSON(w, map[string]interface{}{
		"ok":      true,
		"message": "stack cleared",
	})
}

// --- Session endpoints ---

func (srv *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	session := srv.sessions.CreateSession()
	respondJSON(w, map[string]interface{}{
		"id":         session.ID,
		"created_at": session.CreatedAt,
	})
}

func (srv *Server) handleSessionList(w http.ResponseWriter, r *http.Request) {
	sessions := srv.sessions.ListSessionDetails()
	result := make([]map[string]interface{}, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, map[string]interface{}{
			"id":          session.ID,
			"stack_depth": len(session.Stack),
			"created_at":  session.CreatedAt,
			"last_used":   session.LastUsed,
		})
	}
	respondJSON(w, map[string]interface{}{
		"sessions": result,
		"count":    len(result),
	})
}

func (srv *Server) handleSessionDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpError(w, "session id required", http.StatusBadRequest)
		return
	}

	if !srv.sessions.DeleteSession(id) {
		httpError(w, fmt.Sprintf("session not found: %s", id), http.StatusNotFound)
		return
	}

	respondJSON(w, map[string]interface{}{
		"ok":      true,
		"message": fmt.Sprintf("session %s deleted", id),
	})
}

func (srv *Server) handleSessionStack(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpError(w, "session id required", http.StatusBadRequest)
		return
	}

	session := srv.sessions.GetSession(id)
	if session == nil {
		httpError(w, fmt.Sprintf("session not found: %s", id), http.StatusNotFound)
		return
	}

	respondJSON(w, map[string]interface{}{
		"session_id": session.ID,
		"stack":      session.Stack,
		"depth":      len(session.Stack),
	})
}

func (srv *Server) handleVerbose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, "invalid JSON, expected {\"enabled\": true/false}", http.StatusBadRequest)
		return
	}
	srv.vm.Verbose = req.Enabled
	respondJSON(w, map[string]interface{}{
		"ok":      true,
		"verbose": srv.vm.Verbose,
	})
}

func (srv *Server) handleWordMeta(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		httpError(w, "name required", http.StatusBadRequest)
		return
	}

	var meta struct {
		Stack       string   `json:"stack,omitempty"`
		Description string   `json:"description,omitempty"`
		Tags        []string `json:"tags,omitempty"`
		Author      string   `json:"author,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&meta); err != nil {
		httpError(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	upperName := strings.ToUpper(name)

	// Get or create catalog entry
	entry := srv.vm.GetCatalogEntry(upperName)
	if entry == nil {
		entry = &forth.CatalogEntry{Name: upperName}
	}

	// Update only provided fields
	if meta.Stack != "" {
		entry.Stack = meta.Stack
	}
	if meta.Description != "" {
		entry.Description = meta.Description
	}
	if meta.Tags != nil {
		entry.Tags = meta.Tags
	}
	if meta.Author != "" {
		entry.Author = meta.Author
	}

	srv.vm.SetCatalogEntry(entry)

	respondJSON(w, map[string]interface{}{
		"ok":   true,
		"word": upperName,
		"meta": entry,
	})
}

func (srv *Server) handleVerboseGet(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, map[string]interface{}{
		"verbose": srv.vm.Verbose,
	})
}

// Handler returns the HTTP handler
func (srv *Server) Handler() http.Handler {
	return srv.mux
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (srv *Server) handleWordHistory(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		httpError(w, "name required", http.StatusBadRequest)
		return
	}

	entry := srv.vm.GetCatalogEntry(name)
	if entry == nil {
		httpError(w, fmt.Sprintf("word '%s' not found in catalog", name), http.StatusNotFound)
		return
	}

	respondJSON(w, map[string]interface{}{
		"name":            entry.Name,
		"current_version": entry.Version,
		"created":         entry.Created,
		"updated_at":      entry.UpdatedAt,
		"history":         entry.History,
	})
}

func (srv *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpError(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	clientChan := make(chan string, 64)
	srv.hub.Register(clientChan)
	defer srv.hub.Unregister(clientChan)

	// Send initial connection event
	fmt.Fprintf(w, "event: connected\ndata: {}\n\n")
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, open := <-clientChan:
			if !open {
				return
			}
			fmt.Fprint(w, msg)
			flusher.Flush()
		}
	}
}

func httpError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":    false,
		"error": msg,
	})
}
