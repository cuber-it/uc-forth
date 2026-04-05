package forth

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	vm := New()
	if vm == nil {
		t.Fatal("New() returned nil")
	}
	if len(vm.Stack) != 0 {
		t.Errorf("expected empty stack, got %d elements", len(vm.Stack))
	}
	if len(vm.Dictionary) == 0 {
		t.Error("expected non-empty dictionary after New()")
	}
}

func TestPushPop(t *testing.T) {
	vm := New()
	vm.Push(42)
	vm.Push(99)

	val := vm.MustPop()
	if val != 99 {
		t.Errorf("expected 99, got %d", val)
	}
	val = vm.MustPop()
	if val != 42 {
		t.Errorf("expected 42, got %d", val)
	}
}

func TestStackUnderflow(t *testing.T) {
	vm := New()
	_, err := vm.Pop()
	if err == nil {
		t.Error("expected error on empty stack pop")
	}
}

func TestEvalArithmetic(t *testing.T) {
	tests := []struct {
		input    string
		expected []int
	}{
		{"1 2 +", []int{3}},
		{"10 3 -", []int{7}},
		{"3 4 *", []int{12}},
		{"10 3 /MOD", []int{1, 3}},
		{"5", []int{5}},
		{"1 2 3", []int{1, 2, 3}},
	}

	for _, tt := range tests {
		vm := New()
		result := vm.Eval(tt.input)
		if strings.HasPrefix(result, "Error:") {
			t.Errorf("Eval(%q) returned error: %s", tt.input, result)
			continue
		}
		stack := vm.StackContents()
		if len(stack) != len(tt.expected) {
			t.Errorf("Eval(%q): stack depth %d, expected %d", tt.input, len(stack), len(tt.expected))
			continue
		}
		for i, v := range tt.expected {
			if stack[i] != v {
				t.Errorf("Eval(%q): stack[%d]=%d, expected %d", tt.input, i, stack[i], v)
			}
		}
	}
}

func TestEvalWordDefinition(t *testing.T) {
	vm := New()
	result := vm.Eval(": DOUBLE DUP + ;")
	if strings.HasPrefix(result, "Error:") {
		t.Fatalf("defining DOUBLE failed: %s", result)
	}

	result = vm.Eval("5 DOUBLE")
	if strings.HasPrefix(result, "Error:") {
		t.Fatalf("executing DOUBLE failed: %s", result)
	}

	stack := vm.StackContents()
	if len(stack) != 1 || stack[0] != 10 {
		t.Errorf("expected [10], got %v", stack)
	}
}

func TestEvalOutput(t *testing.T) {
	vm := New()
	result := vm.Eval("42 .")
	if !strings.Contains(result, "42") {
		t.Errorf("expected output containing '42', got %q", result)
	}
}

func TestEvalError(t *testing.T) {
	vm := New()
	result := vm.Eval("NONEXISTENT-WORD")
	if !strings.HasPrefix(result, "Error:") {
		t.Errorf("expected error for undefined word, got %q", result)
	}
}

func TestStackDepth(t *testing.T) {
	vm := New()
	vm.Eval("1 2 3")
	result := vm.Eval("DEPTH")
	stack := vm.StackContents()
	if stack[len(stack)-1] != 3 {
		t.Errorf("expected DEPTH=3, got %v (result: %s)", stack, result)
	}
}

func TestReturnStack(t *testing.T) {
	vm := New()
	vm.RPush(42)
	val, err := vm.RPop()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 42 {
		t.Errorf("expected 42, got %d", val)
	}
}

func TestVariable(t *testing.T) {
	vm := New()
	vm.Eval("VARIABLE X")
	vm.Eval("42 X !")
	vm.Eval("X @")
	stack := vm.StackContents()
	if len(stack) != 1 || stack[0] != 42 {
		t.Errorf("expected [42], got %v", stack)
	}
}

func TestConstant(t *testing.T) {
	vm := New()
	vm.Eval("99 CONSTANT NINETY-NINE")
	vm.Eval("NINETY-NINE")
	stack := vm.StackContents()
	if len(stack) != 1 || stack[0] != 99 {
		t.Errorf("expected [99], got %v", stack)
	}
}

func TestFindWord(t *testing.T) {
	vm := New()
	w := vm.FindWord("DUP")
	if w == nil {
		t.Error("expected to find DUP")
	}
	w = vm.FindWord("dup")
	if w == nil {
		t.Error("expected case-insensitive lookup to find dup")
	}
	w = vm.FindWord("NONEXISTENT")
	if w != nil {
		t.Error("expected nil for nonexistent word")
	}
}

func TestWordList(t *testing.T) {
	vm := New()
	words := vm.WordList()
	if len(words) == 0 {
		t.Error("expected non-empty word list")
	}
	found := false
	for _, w := range words {
		if w == "DUP" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected DUP in word list")
	}
}

func TestStringStorage(t *testing.T) {
	vm := New()
	idx := vm.storeString("hello")
	str, ok := vm.getString(idx)
	if !ok {
		t.Fatal("expected to retrieve string")
	}
	if str != "hello" {
		t.Errorf("expected 'hello', got %q", str)
	}
}

func TestMemory(t *testing.T) {
	vm := New()
	vm.Memory[100] = 42
	if vm.Memory[100] != 42 {
		t.Errorf("expected memory[100]=42, got %d", vm.Memory[100])
	}
}

func TestSession(t *testing.T) {
	vm := New()
	mgr := NewSessionManager(vm)
	s := mgr.CreateSession()
	if s == nil {
		t.Fatal("expected non-nil session")
	}
	if s.ID == "" {
		t.Error("expected non-empty session ID")
	}

	result := vm.EvalInSession(s, "1 2 +")
	if strings.HasPrefix(result, "Error:") {
		t.Errorf("session eval failed: %s", result)
	}
	if len(s.Stack) != 1 || s.Stack[0] != 3 {
		t.Errorf("expected session stack [3], got %v", s.Stack)
	}

	// Main stack should be unaffected
	if len(vm.Stack) != 0 {
		t.Errorf("expected empty main stack, got %v", vm.Stack)
	}
}
