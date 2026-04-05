"""Unit tests for the uc-forth Python VM."""

import pytest


class TestStack:
    def test_push_pop(self, vm):
        vm.push(42)
        vm.push(99)
        val, err = vm.pop()
        assert err is None
        assert val == 99
        val, err = vm.pop()
        assert err is None
        assert val == 42

    def test_underflow(self, vm):
        _, err = vm.pop()
        assert err is not None

    def test_must_pop(self, vm):
        vm.push(42)
        assert vm.must_pop() == 42

    def test_peek(self, vm):
        vm.push(42)
        val, err = vm.peek()
        assert err is None
        assert val == 42
        assert len(vm.stack) == 1  # not consumed

    def test_stack_contents(self, vm):
        vm.eval("1 2 3")
        assert vm.stack_contents() == [1, 2, 3]

    def test_depth(self, vm):
        vm.eval("1 2 3 DEPTH")
        assert vm.stack_contents() == [1, 2, 3, 3]


class TestReturnStack:
    def test_rpush_rpop(self, vm):
        vm.rpush(42)
        val, err = vm.rpop()
        assert err is None
        assert val == 42

    def test_rpop_empty(self, vm):
        _, err = vm.rpop()
        assert err is not None


class TestEval:
    def test_arithmetic(self, vm):
        cases = [
            ("1 2 +", [3]),
            ("10 3 -", [7]),
            ("3 4 *", [12]),
            ("10 3 /MOD", [1, 3]),
            ("5", [5]),
            ("1 2 3", [1, 2, 3]),
        ]
        for code, expected in cases:
            v = self._fresh_vm()
            v.eval(code)
            assert v.stack_contents() == expected, f"Failed: {code}"

    def test_output(self, vm):
        result = vm.eval("42 .")
        assert "42" in result

    def test_error(self, vm):
        result = vm.eval("NONEXISTENT-WORD")
        assert result.startswith("Error:")

    def test_ok_suffix(self, vm):
        result = vm.eval("1 2 +")
        assert result.endswith("ok")

    @staticmethod
    def _fresh_vm():
        from uc_forth import VM, register_all
        v = VM()
        register_all(v)
        return v


class TestWordDefinition:
    def test_define_and_execute(self, vm):
        vm.eval(": DOUBLE DUP + ;")
        vm.eval("5 DOUBLE")
        assert vm.stack_contents() == [10]

    def test_nested_definitions(self, vm):
        vm.eval(": DOUBLE DUP + ;")
        vm.eval(": QUAD DOUBLE DOUBLE ;")
        vm.eval("3 QUAD")
        assert vm.stack_contents() == [12]

    def test_recursive(self, vm):
        vm.eval(": FACTORIAL DUP 1 > IF DUP 1 - RECURSE * ELSE DROP 1 THEN ;")
        vm.eval("5 FACTORIAL")
        assert vm.stack_contents() == [120]


class TestVariable:
    def test_basic(self, vm):
        vm.eval("VARIABLE X")
        vm.eval("42 X !")
        vm.eval("X @")
        assert vm.stack_contents() == [42]

    def test_increment(self, vm):
        vm.eval("VARIABLE X")
        vm.eval("10 X !")
        vm.eval("5 X +!")
        vm.eval("X @")
        assert vm.stack_contents() == [15]


class TestConstant:
    def test_basic(self, vm):
        vm.eval("99 CONSTANT C")
        vm.eval("C")
        assert vm.stack_contents() == [99]


class TestFindWord:
    def test_found(self, vm):
        w = vm.find_word("DUP")
        assert w is not None

    def test_case_insensitive(self, vm):
        w = vm.find_word("dup")
        assert w is not None

    def test_not_found(self, vm):
        w = vm.find_word("NONEXISTENT")
        assert w is None


class TestWordList:
    def test_non_empty(self, vm):
        words = vm.word_list()
        assert len(words) > 0

    def test_contains_dup(self, vm):
        words = vm.word_list()
        assert "DUP" in words


class TestStrings:
    def test_store_retrieve(self, vm):
        idx = vm.store_string("hello")
        s, ok = vm.get_string(idx)
        assert ok
        assert s == "hello"

    def test_negative_index(self, vm):
        idx = vm.store_string("test")
        assert idx < 0  # strings use negative indices


class TestMemory:
    def test_direct_access(self, vm):
        vm.memory[100] = 42
        assert vm.memory[100] == 42

    def test_allot(self, vm):
        vm.eval("HERE")
        vm.eval("3 ALLOT")
        vm.eval("HERE")
        stack = vm.stack_contents()
        assert stack[1] - stack[0] == 3


class TestSession:
    def test_create(self, vm):
        from uc_forth.session import SessionManager
        mgr = SessionManager(vm)
        s = mgr.create_session()
        assert s is not None
        assert s.session_id != ""

    def test_isolated_stack(self, vm):
        from uc_forth.session import SessionManager, eval_in_session
        mgr = SessionManager(vm)
        s = mgr.create_session()

        eval_in_session(vm, s, "1 2 +")
        assert s.stack == [3]
        assert vm.stack == []  # main stack unaffected

    def test_list_sessions(self, vm):
        from uc_forth.session import SessionManager
        mgr = SessionManager(vm)
        mgr.create_session()
        mgr.create_session()
        assert len(mgr.list_sessions()) == 2

    def test_delete_session(self, vm):
        from uc_forth.session import SessionManager
        mgr = SessionManager(vm)
        s = mgr.create_session()
        assert mgr.delete_session(s.session_id)
        assert mgr.get_session(s.session_id) is None
