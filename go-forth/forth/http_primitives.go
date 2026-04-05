package forth

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RegisterHTTPPrimitives adds HTTP words to the VM
func RegisterHTTPPrimitives(vm *VM) {
	// HTTP-GET ( url-str -- body-str status )
	prim(vm, "HTTP-GET", func(vm *VM) {
		urlIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		url, ok := vm.getString(urlIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			vm.Abort(fmt.Sprintf("HTTP-GET: %v", err))
			return
		}

		body, status := httpDo(vm, req)
		if vm.aborted {
			return
		}
		vm.Push(vm.storeString(body))
		vm.Push(status)
	})

	// HTTP-POST ( body-str url-str -- response-str status )
	prim(vm, "HTTP-POST", func(vm *VM) {
		urlIdx := vm.MustPop()
		bodyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		url, ok1 := vm.getString(urlIdx)
		reqBody, ok2 := vm.getString(bodyIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}

		req, err := http.NewRequest("POST", url, strings.NewReader(reqBody))
		if err != nil {
			vm.Abort(fmt.Sprintf("HTTP-POST: %v", err))
			return
		}

		body, status := httpDo(vm, req)
		if vm.aborted {
			return
		}
		vm.Push(vm.storeString(body))
		vm.Push(status)
	})

	// HTTP-PUT ( body-str url-str -- response-str status )
	prim(vm, "HTTP-PUT", func(vm *VM) {
		urlIdx := vm.MustPop()
		bodyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		url, ok1 := vm.getString(urlIdx)
		reqBody, ok2 := vm.getString(bodyIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}

		req, err := http.NewRequest("PUT", url, strings.NewReader(reqBody))
		if err != nil {
			vm.Abort(fmt.Sprintf("HTTP-PUT: %v", err))
			return
		}

		body, status := httpDo(vm, req)
		if vm.aborted {
			return
		}
		vm.Push(vm.storeString(body))
		vm.Push(status)
	})

	// HTTP-DELETE ( url-str -- response-str status )
	prim(vm, "HTTP-DELETE", func(vm *VM) {
		urlIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		url, ok := vm.getString(urlIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		req, err := http.NewRequest("DELETE", url, nil)
		if err != nil {
			vm.Abort(fmt.Sprintf("HTTP-DELETE: %v", err))
			return
		}

		body, status := httpDo(vm, req)
		if vm.aborted {
			return
		}
		vm.Push(vm.storeString(body))
		vm.Push(status)
	})

	// HTTP-HEADER! ( value-str name-str -- )
	prim(vm, "HTTP-HEADER!", func(vm *VM) {
		nameIdx := vm.MustPop()
		valueIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok1 := vm.getString(nameIdx)
		value, ok2 := vm.getString(valueIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		vm.HTTPHeaders[name] = value
	})

	// HTTP-HEADERS-CLEAR ( -- )
	prim(vm, "HTTP-HEADERS-CLEAR", func(vm *VM) {
		vm.HTTPHeaders = make(map[string]string)
	})

	// Catalog entries for http
	httpEntries := map[string][2]string{
		"HTTP-GET":           {"( url -- body status )", "HTTP GET request, returns body and status code"},
		"HTTP-POST":          {"( body url -- response status )", "HTTP POST request with body"},
		"HTTP-PUT":           {"( body url -- response status )", "HTTP PUT request with body"},
		"HTTP-DELETE":        {"( url -- response status )", "HTTP DELETE request"},
		"HTTP-HEADER!":       {"( value name -- )", "Set a header for the next HTTP request"},
		"HTTP-HEADERS-CLEAR": {"( -- )", "Clear all HTTP headers"},
	}
	for name, info := range httpEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "http"},
		})
	}
}

// httpDo applies headers, executes request, clears headers, returns body and status.
func httpDo(vm *VM, req *http.Request) (string, int) {
	for name, value := range vm.HTTPHeaders {
		req.Header.Set(name, value)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		vm.Abort(fmt.Sprintf("%s: %v", req.Method, err))
		return "", 0
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		vm.Abort(fmt.Sprintf("%s: read body: %v", req.Method, err))
		return "", 0
	}

	vm.HTTPHeaders = make(map[string]string)
	return string(data), resp.StatusCode
}

