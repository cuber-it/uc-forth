"""uc-forth session management — 1:1 port from Go session.go."""

import secrets
import threading
import time
from dataclasses import dataclass, field
from typing import Optional

from uc_forth.vm import VM


def generate_session_id() -> str:
    """Create a unique session ID using 8 random bytes as hex."""
    return secrets.token_hex(8)


@dataclass
class Session:
    """An independent Forth session with its own stacks, sharing the VM dictionary."""
    session_id: str = ""
    stack: list = field(default_factory=list)
    return_stack: list = field(default_factory=list)
    created_at: float = 0.0
    last_used: float = 0.0
    lock: threading.Lock = field(default_factory=threading.Lock)


class SessionManager:
    """Manages multiple sessions on a shared VM."""

    def __init__(self, vm: VM):
        self.sessions: dict[str, Session] = {}
        self.vm: VM = vm
        self._mu = threading.RLock()

    def create_session(self) -> Session:
        """Create a new session with its own stacks."""
        with self._mu:
            session = Session(
                session_id=generate_session_id(),
                stack=[],
                return_stack=[],
                created_at=time.time(),
                last_used=time.time(),
            )
            self.sessions[session.session_id] = session
            return session

    def new_session(self, session_id: str) -> Session:
        """Create a new session with a given ID (backwards compatible)."""
        with self._mu:
            session = Session(
                session_id=session_id,
                stack=[],
                return_stack=[],
                created_at=time.time(),
                last_used=time.time(),
            )
            self.sessions[session_id] = session
            return session

    def get_session(self, session_id: str) -> Optional[Session]:
        """Retrieve a session by ID."""
        with self._mu:
            session = self.sessions.get(session_id)
            if session is not None:
                session.last_used = time.time()
            return session

    def delete_session(self, session_id: str) -> bool:
        """Remove a session. Returns True if it existed."""
        with self._mu:
            if session_id not in self.sessions:
                return False
            del self.sessions[session_id]
            return True

    def list_sessions(self) -> list[str]:
        """Return all session IDs."""
        with self._mu:
            return list(self.sessions.keys())

    def list_session_details(self) -> list[Session]:
        """Return all sessions with metadata."""
        with self._mu:
            return list(self.sessions.values())


def eval_in_session(vm: VM, session: Session, input_str: str) -> str:
    """Evaluate Forth code in the context of a session's stacks.

    Saves/restores the VM's stack, return_stack, and output so that
    the session is isolated from the VM's default state.
    """
    with session.lock:
        # Save VM's current state
        saved_stack = vm.stack
        saved_return_stack = vm.return_stack
        saved_output = vm.output

        # Set VM to session's stacks
        vm.stack = session.stack
        vm.return_stack = session.return_stack
        vm.output = ""

        # Run eval logic (same as Eval but without creating a new output)
        vm.aborted = False
        vm.input_buffer = vm.tokenize(input_str)
        vm.input_pos = 0

        while vm.input_pos < len(vm.input_buffer) and not vm.aborted:
            token, ok = vm.next_token()
            if not ok:
                break

            if vm.compiling:
                vm._compile_token(token)
            else:
                vm._interpret_token(token)

        if not vm.aborted and not vm.compiling:
            vm.output += " ok"

        output = vm.output.strip()

        # Copy resulting stacks back to session
        session.stack = list(vm.stack)
        session.return_stack = list(vm.return_stack)

        # Restore VM's original state
        vm.stack = saved_stack
        vm.return_stack = saved_return_stack
        vm.output = saved_output

        return output
