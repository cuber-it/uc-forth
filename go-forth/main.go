package main

import (
	"bufio"
	"embed"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/cuber-it/uc-forth/go-forth/forth"
	"github.com/cuber-it/uc-forth/go-forth/server"
)

// Standard library embedded into the binary so forth4minds is self-contained
// (no external core/ directory needed at runtime — mirrors prolog's base.plg).
//
//go:embed core/core.fth core/init.fth
var coreFS embed.FS

func main() {
	port := flag.Int("port", 4000, "HTTP server port")
	repl := flag.Bool("repl", false, "start interactive REPL")
	noServer := flag.Bool("no-server", false, "disable HTTP server")
	loadCatalog := flag.String("load", "", "load a catalog file on startup")
	catalogFile := flag.String("catalog", "", "catalog file path for auto-persistence")
	verbose := flag.Bool("v", false, "verbose logging to stdout")
	flag.Parse()

	// Create the Forth VM
	vm := forth.New()
	vm.Verbose = *verbose

	// Bootstrap core.fth, kernel catalog, and standard modules
	loadCore(vm)
	forth.RegisterBuiltinCatalog(vm)
	loadInit(vm)

	// Enable catalog auto-persistence
	catalogPath := *catalogFile
	if catalogPath == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			catalogPath = filepath.Join(homeDir, ".uc-forth", "catalog.json")
		}
	}
	if catalogPath != "" {
		vm.EnableAutoSave(catalogPath)
	}

	// Signal handler for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		if vm.CatalogFile != "" {
			_ = vm.CatalogSave(vm.CatalogFile)
		}
		os.Exit(0)
	}()

	// Load catalog if specified
	if *loadCatalog != "" {
		if err := vm.CatalogLoadFile(*loadCatalog); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not load catalog %s: %v\n", *loadCatalog, err)
		} else {
			fmt.Printf("Loaded catalog: %s\n", *loadCatalog)
		}
	}

	// Start HTTP server
	if !*noServer {
		webDir := findDir("web")
		srv := server.New(vm, webDir)
		go func() {
			addr := fmt.Sprintf(":%d", *port)
			fmt.Printf("uc-forth server listening on http://localhost%s\n", addr)
			if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
				fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
				os.Exit(1)
			}
		}()
	}

	// REPL mode
	if *repl {
		runREPL(vm)
	} else if !*noServer {
		// Server mode without REPL — block forever
		select {}
	}
}

// findDir locates a shared directory (core/, web/) relative to the executable or CWD.
func findDir(name string) string {
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
		for _, rel := range []string{"../" + name, "../../" + name} {
			dir := filepath.Join(filepath.Dir(exe), rel)
			if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
				return dir
			}
		}
	}
	if fi, err := os.Stat("../" + name); err == nil && fi.IsDir() {
		return "../" + name
	}
	if fi, err := os.Stat(name); err == nil && fi.IsDir() {
		return name
	}
	return ""
}

func loadFthData(vm *forth.VM, label string, data []byte) int {
	loaded := 0
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "\\") {
			continue
		}
		result := vm.Eval(line)
		if strings.HasPrefix(result, "Error:") {
			fmt.Fprintf(os.Stderr, "%s: %s (line: %s)\n", label, result, line)
		} else {
			loaded++
		}
	}
	return loaded
}

func loadFthFile(vm *forth.VM, path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return loadFthData(vm, filepath.Base(path), data), nil
}

func loadCore(vm *forth.VM) {
	data, err := coreFS.ReadFile("core/core.fth")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: embedded core.fth missing: %v\n", err)
		return
	}
	loaded := loadFthData(vm, "core.fth", data)
	fmt.Printf("uc-forth v1.0 — loaded %d core definitions\n", loaded)
}

func loadInit(vm *forth.VM) {
	data, err := coreFS.ReadFile("core/init.fth")
	if err != nil {
		return
	}
	loadFthData(vm, "init.fth", data)
}

func runREPL(vm *forth.VM) {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("> ")

	for scanner.Scan() {
		line := scanner.Text()

		// REPL commands
		switch strings.TrimSpace(strings.ToLower(line)) {
		case "/quit", "/bye", "/exit":
			fmt.Println("Bye.")
			return
		case "/stack":
			stack := vm.StackContents()
			fmt.Printf("<%d> ", len(stack))
			for _, val := range stack {
				fmt.Printf("%d ", val)
			}
			fmt.Println()
			fmt.Print("> ")
			continue
		case "/clear":
			vm.Stack = vm.Stack[:0]
			fmt.Println("Stack cleared.")
			fmt.Print("> ")
			continue
		case "/save":
			if err := vm.CatalogSave("catalog.json"); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			} else {
				fmt.Println("Catalog saved to catalog.json")
			}
			fmt.Print("> ")
			continue
		}

		if line == "" {
			fmt.Print("> ")
			continue
		}

		result := vm.Eval(line)
		fmt.Println(result)
		fmt.Print("> ")
	}
}

func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
