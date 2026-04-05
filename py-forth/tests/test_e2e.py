"""E2E tests — run shared .fth test files through Python VM."""

import os
import pytest

TESTS_DIR = os.path.join(os.path.dirname(__file__), "..", "..", "tests")
HARNESS = os.path.join(TESTS_DIR, "harness.fth")


def load_fth(vm, path):
    """Load a .fth file line by line, return list of errors."""
    errors = []
    with open(path) as f:
        for i, line in enumerate(f, 1):
            line = line.strip()
            if not line or line.startswith("\\"):
                continue
            result = vm.eval(line)
            if result.startswith("Error:"):
                errors.append(f"{os.path.basename(path)}:{i}: {result} (line: {line})")
    return errors


def run_e2e(vm, test_file):
    """Load harness + test file and check results."""
    errors = load_fth(vm, HARNESS)
    assert not errors, f"Harness errors: {errors}"

    errors = load_fth(vm, os.path.join(TESTS_DIR, test_file))
    assert not errors, f"Test errors: {errors}"

    # Check FAILED-TESTS variable
    failed_word = vm.find_word("FAILED-TESTS")
    assert failed_word is not None, "FAILED-TESTS variable not found"
    failed = vm.memory[failed_word.data]

    total_word = vm.find_word("TOTAL-TESTS")
    total = vm.memory[total_word.data]

    assert failed == 0, f"{test_file}: {failed} of {total} tests failed"


def test_e2e_core(vm):
    run_e2e(vm, "core.fth")


def test_e2e_definitions(vm):
    run_e2e(vm, "definitions.fth")


def test_e2e_control(vm):
    run_e2e(vm, "control.fth")


def test_e2e_strings(vm):
    run_e2e(vm, "strings.fth")


def test_e2e_variables(vm):
    run_e2e(vm, "variables.fth")
