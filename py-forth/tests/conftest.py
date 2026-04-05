"""Shared fixtures for uc-forth Python tests."""

import os
import sys
import pytest

# Ensure py-forth is importable
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))


@pytest.fixture
def vm():
    """Create a fully bootstrapped VM."""
    from uc_forth import create_vm
    return create_vm()


@pytest.fixture
def raw_vm():
    """Create a VM with only kernel primitives (no core.fth)."""
    from uc_forth import VM, register_all
    v = VM()
    register_all(v)
    return v
