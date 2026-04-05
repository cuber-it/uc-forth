package forth

import (
	"crypto/rand"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Session represents an independent Forth session with its own stacks
// but sharing the dictionary with the VM
type Session struct {
	ID          string
	Stack       []int
	ReturnStack []int
	CreatedAt   time.Time
	LastUsed    time.Time
	mu          sync.Mutex
}

// SessionManager manages multiple sessions on a shared VM
type SessionManager struct {
	sessions map[string]*Session
	vm       *VM
	mu       sync.RWMutex
}

// NewSessionManager creates a session manager for a VM
func NewSessionManager(vm *VM) *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
		vm:       vm,
	}
}

// GenerateSessionID creates a unique session ID without external dependencies
func GenerateSessionID() string {
	buf := make([]byte, 8)
	_, err := rand.Read(buf)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", buf)
}

// CreateSession creates a new session with its own stacks
func (sm *SessionManager) CreateSession() *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session := &Session{
		ID:          GenerateSessionID(),
		Stack:       make([]int, 0, 256),
		ReturnStack: make([]int, 0, 128),
		CreatedAt:   time.Now(),
		LastUsed:    time.Now(),
	}
	sm.sessions[session.ID] = session
	return session
}

// NewSession creates a new session with a given ID (backwards compatible)
func (sm *SessionManager) NewSession(id string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session := &Session{
		ID:          id,
		Stack:       make([]int, 0, 256),
		ReturnStack: make([]int, 0, 128),
		CreatedAt:   time.Now(),
		LastUsed:    time.Now(),
	}
	sm.sessions[id] = session
	return session
}

// GetSession retrieves a session by ID
func (sm *SessionManager) GetSession(id string) *Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	session := sm.sessions[id]
	if session != nil {
		session.LastUsed = time.Now()
	}
	return session
}

// DeleteSession removes a session
func (sm *SessionManager) DeleteSession(id string) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if _, exists := sm.sessions[id]; !exists {
		return false
	}
	delete(sm.sessions, id)
	return true
}

// ListSessions returns all session IDs
func (sm *SessionManager) ListSessions() []string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	ids := make([]string, 0, len(sm.sessions))
	for id := range sm.sessions {
		ids = append(ids, id)
	}
	return ids
}

// ListSessionDetails returns all sessions with metadata
func (sm *SessionManager) ListSessionDetails() []*Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	result := make([]*Session, 0, len(sm.sessions))
	for _, session := range sm.sessions {
		result = append(result, session)
	}
	return result
}

// EvalInSession evaluates Forth code in the context of a session's stacks
func (vm *VM) EvalInSession(session *Session, input string) string {
	session.mu.Lock()
	defer session.mu.Unlock()

	// Save VM's current state
	savedStack := vm.Stack
	savedReturnStack := vm.ReturnStack
	savedOutput := vm.Output

	// Set VM to session's stacks
	vm.Stack = session.Stack
	vm.ReturnStack = session.ReturnStack
	vm.Output = strings.Builder{}

	// Run eval logic (same as Eval but without creating a new output)
	vm.aborted = false
	vm.InputBuffer = Tokenize(input)
	vm.InputPos = 0

	for vm.InputPos < len(vm.InputBuffer) && !vm.aborted {
		token, ok := vm.NextToken()
		if !ok {
			break
		}

		if vm.Compiling {
			vm.compileToken(token)
		} else {
			vm.interpretToken(token)
		}
	}

	if !vm.aborted && !vm.Compiling {
		vm.Output.WriteString(" ok")
	}

	output := strings.TrimSpace(vm.Output.String())

	// Copy resulting stacks back to session
	session.Stack = make([]int, len(vm.Stack))
	copy(session.Stack, vm.Stack)
	session.ReturnStack = make([]int, len(vm.ReturnStack))
	copy(session.ReturnStack, vm.ReturnStack)

	// Restore VM's original state
	vm.Stack = savedStack
	vm.ReturnStack = savedReturnStack
	vm.Output = savedOutput

	return output
}
