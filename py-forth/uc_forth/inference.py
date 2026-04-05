"""Inference/fact-store primitives -- ported from Go inference.go."""

from uc_forth.vm import VM, CatalogEntry, Fact
from uc_forth.primitives import prim

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


def register_inference_primitives(vm: VM) -> None:
    """Add inference/fact-store words and their catalog entries to the VM."""

    # ASSERT ( object-str predicate-str subject-str -- )
    def _assert(vm: VM) -> None:
        subject_idx = vm.must_pop()
        predicate_idx = vm.must_pop()
        object_idx = vm.must_pop()
        if vm.aborted:
            return
        subject, ok1 = vm.get_string(subject_idx)
        predicate, ok2 = vm.get_string(predicate_idx)
        obj, ok3 = vm.get_string(object_idx)
        if not ok1 or not ok2 or not ok3:
            vm.abort("invalid string reference")
            return
        # Don't add duplicates
        for fact in vm.facts:
            if fact.subject == subject and fact.predicate == predicate and fact.object == obj:
                return
        vm.facts.append(Fact(subject=subject, predicate=predicate, object=obj))

    prim(vm, "ASSERT", _assert)

    # RETRACT ( object-str predicate-str subject-str -- )
    def _retract(vm: VM) -> None:
        subject_idx = vm.must_pop()
        predicate_idx = vm.must_pop()
        object_idx = vm.must_pop()
        if vm.aborted:
            return
        subject, ok1 = vm.get_string(subject_idx)
        predicate, ok2 = vm.get_string(predicate_idx)
        obj, ok3 = vm.get_string(object_idx)
        if not ok1 or not ok2 or not ok3:
            vm.abort("invalid string reference")
            return
        for index in range(len(vm.facts)):
            fact = vm.facts[index]
            if fact.subject == subject and fact.predicate == predicate and fact.object == obj:
                vm.facts.pop(index)
                return

    prim(vm, "RETRACT", _retract)

    # QUERY? ( predicate-str subject-str -- result-str )
    def _query(vm: VM) -> None:
        subject_idx = vm.must_pop()
        predicate_idx = vm.must_pop()
        if vm.aborted:
            return
        subject, ok1 = vm.get_string(subject_idx)
        predicate, ok2 = vm.get_string(predicate_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        results = []
        for fact in vm.facts:
            subject_match = subject == "*" or fact.subject == subject
            predicate_match = predicate == "*" or fact.predicate == predicate
            if subject_match and predicate_match:
                results.append(fact.object)
        vm.push(vm.store_string("\n".join(results)))

    prim(vm, "QUERY?", _query)

    # QUERY-SUBJECT? ( predicate-str object-str -- result-str )
    def _query_subject(vm: VM) -> None:
        object_idx = vm.must_pop()
        predicate_idx = vm.must_pop()
        if vm.aborted:
            return
        predicate, ok1 = vm.get_string(predicate_idx)
        obj, ok2 = vm.get_string(object_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        results = []
        for fact in vm.facts:
            predicate_match = predicate == "*" or fact.predicate == predicate
            object_match = obj == "*" or fact.object == obj
            if predicate_match and object_match:
                results.append(fact.subject)
        vm.push(vm.store_string("\n".join(results)))

    prim(vm, "QUERY-SUBJECT?", _query_subject)

    # FACT-COUNT ( -- n )
    def _fact_count(vm: VM) -> None:
        vm.push(len(vm.facts))

    prim(vm, "FACT-COUNT", _fact_count)

    # FACTS. ( -- )
    def _facts_print(vm: VM) -> None:
        for fact in vm.facts:
            vm.write_string(f"{fact.subject} {fact.predicate} {fact.object}\n")

    prim(vm, "FACTS.", _facts_print)

    # FACTS-CLEAR ( -- )
    def _facts_clear(vm: VM) -> None:
        vm.facts.clear()

    prim(vm, "FACTS-CLEAR", _facts_clear)

    # Catalog entries
    entries = {
        "ASSERT":         ("( object-str predicate-str subject-str -- )", "Add a fact triple (no duplicates)"),
        "RETRACT":        ("( object-str predicate-str subject-str -- )", "Remove a fact triple"),
        "QUERY?":         ("( predicate-str subject-str -- result-str )", "Find objects matching subject+predicate (* = wildcard)"),
        "QUERY-SUBJECT?": ("( predicate-str object-str -- result-str )", "Find subjects matching predicate+object (* = wildcard)"),
        "FACT-COUNT":     ("( -- n )", "Number of stored facts"),
        "FACTS.":         ("( -- )", "Print all facts"),
        "FACTS-CLEAR":    ("( -- )", "Clear all facts"),
    }

    for name, (stack, description) in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=stack,
            description=description,
            tags=["builtin", "inference"],
        ))
