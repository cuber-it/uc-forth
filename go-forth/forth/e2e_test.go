package forth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// loadForthFile reads a .fth file and evaluates it line by line.
func loadForthFile(t *testing.T, vm *VM, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read %s: %v", path, err)
	}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "\\") {
			continue
		}
		result := vm.Eval(line)
		if strings.HasPrefix(result, "Error:") {
			t.Errorf("%s:%d: %s (line: %s)", filepath.Base(path), i+1, result, line)
		}
	}
}

// newTestVM creates a bootstrapped VM with core.fth loaded.
func newTestVM(t *testing.T) *VM {
	t.Helper()
	vm := New()

	// Load core.fth — try ../core/ (shared) and then ./core/ (legacy)
	var coreDir string
	for _, candidate := range []string{filepath.Join("..", "..", "core"), filepath.Join("..", "core")} {
		if _, err := os.Stat(filepath.Join(candidate, "core.fth")); err == nil {
			coreDir = candidate
			break
		}
	}
	if coreDir == "" {
		t.Fatal("could not find core/ directory")
	}

	data, err := os.ReadFile(filepath.Join(coreDir, "core.fth"))
	if err != nil {
		t.Fatalf("could not read core.fth: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "\\") {
			continue
		}
		vm.Eval(line)
	}

	// Load init.fth
	data, err = os.ReadFile(filepath.Join(coreDir, "init.fth"))
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "\\") {
				continue
			}
			vm.Eval(line)
		}
	}

	return vm
}

func runE2ETest(t *testing.T, testFile string) {
	t.Helper()
	vm := newTestVM(t)

	// Load test harness
	harnessPath := filepath.Join("..", "..", "tests", "harness.fth")
	loadForthFile(t, vm, harnessPath)

	// Load test file
	testPath := filepath.Join("..", "..", "tests", testFile)
	loadForthFile(t, vm, testPath)

	// Check results
	failedEntry := vm.FindWord("FAILED-TESTS")
	if failedEntry == nil {
		t.Fatal("FAILED-TESTS variable not found")
	}
	addr := failedEntry.Data
	failed := vm.Memory[addr]
	if failed != 0 {
		totalEntry := vm.FindWord("TOTAL-TESTS")
		total := vm.Memory[totalEntry.Data]
		t.Errorf("%s: %d of %d tests failed", testFile, failed, total)
	}
}

func TestE2E_Core(t *testing.T) {
	runE2ETest(t, "core.fth")
}

func TestE2E_Definitions(t *testing.T) {
	runE2ETest(t, "definitions.fth")
}

func TestE2E_Control(t *testing.T) {
	runE2ETest(t, "control.fth")
}

func TestE2E_Strings(t *testing.T) {
	runE2ETest(t, "strings.fth")
}

func TestE2E_Variables(t *testing.T) {
	runE2ETest(t, "variables.fth")
}
