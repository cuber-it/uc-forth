"""Catalog methods for uc-forth VM — ported from Go catalog.go."""

import json
import os
import sys
from datetime import datetime, timezone

from uc_forth.vm import VM, CatalogEntry, CatalogVersion


def _set_catalog_entry(self, entry: CatalogEntry) -> None:
    """Add or update a catalog entry with version tracking."""
    now = datetime.now(timezone.utc).isoformat()
    key = entry.name.upper()

    with self._mu:
        existing = self.catalog.get(key)
        if existing is not None:
            # Save previous version to history
            timestamp = existing.updated_at if existing.updated_at else existing.created
            history_entry = CatalogVersion(
                version=existing.version,
                code=existing.code,
                author=existing.author,
                timestamp=timestamp,
            )
            entry.history = existing.history + [history_entry]
            entry.version = existing.version + 1
            # Preserve original created timestamp
            if not entry.created:
                entry.created = existing.created
        else:
            entry.version = 1
            if not entry.created:
                entry.created = now

        entry.updated_at = now
        self.catalog[key] = entry

    self._auto_save()


def _get_catalog_entry(self, name: str) -> CatalogEntry | None:
    """Retrieve a catalog entry."""
    with self._mu:
        return self.catalog.get(name.upper())


def _search_by_tag(self, tag: str) -> list[CatalogEntry]:
    """Return all words matching a tag."""
    with self._mu:
        tag_lower = tag.lower()
        results = []
        for entry in self.catalog.values():
            for entry_tag in entry.tags:
                if entry_tag.lower() == tag_lower:
                    results.append(entry)
                    break
        return results


def _search_by_name(self, substring: str) -> list[CatalogEntry]:
    """Return all entries where the name contains the substring (case-insensitive)."""
    with self._mu:
        sub_upper = substring.upper()
        results = []
        for entry in self.catalog.values():
            if sub_upper in entry.name.upper():
                results.append(entry)
        return results


def _search_fuzzy(self, query: str) -> list[CatalogEntry]:
    """Search catalog by name, tags, and description. Scored by relevance."""
    with self._mu:
        query_lower = query.lower()
        words = query_lower.split()

        hits: list[tuple[CatalogEntry, int]] = []

        for entry in self.catalog.values():
            score = 0
            name_lower = entry.name.lower()
            desc_lower = entry.description.lower()

            for word in words:
                if name_lower == word:
                    score += 100
                elif word in name_lower:
                    score += 50

                for tag in entry.tags:
                    tag_lower = tag.lower()
                    if tag_lower == word:
                        score += 30
                    elif word in tag_lower:
                        score += 15

                if word in desc_lower:
                    score += 10

                if word in entry.stack.lower():
                    score += 5

            if score > 0:
                hits.append((entry, score))

        hits.sort(key=lambda item: item[1], reverse=True)
        return [entry for entry, _score in hits]


def _all_catalog_entries(self) -> list[CatalogEntry]:
    """Return the full catalog."""
    with self._mu:
        return list(self.catalog.values())


def _catalog_dump(self) -> bytes:
    """Export the catalog as JSON bytes."""
    entries = self.all_catalog_entries()
    data = {
        "version": "1.0",
        "exported": datetime.now(timezone.utc).isoformat(),
        "word_count": len(entries),
        "words": [_entry_to_dict(entry) for entry in entries],
    }
    return json.dumps(data, indent=2).encode("utf-8")


def _catalog_load(self, data: bytes) -> None:
    """Import a catalog from JSON bytes."""
    parsed = json.loads(data)
    for word_data in parsed.get("words", []):
        entry = _dict_to_entry(word_data)
        self.set_catalog_entry(entry)
        # Eval the code to define the word — but skip builtin words
        # (those come from core.fth and modules, reloading them causes issues
        # with IMMEDIATE words and compile-time stack manipulation)
        if entry.code and entry.author != "forth":
            self.eval(entry.code)


def _catalog_save(self, filename: str) -> None:
    """Save the catalog to a file."""
    data = self.catalog_dump()
    with open(filename, "wb") as fh:
        fh.write(data)


def _catalog_load_file(self, filename: str) -> None:
    """Load a catalog from a file."""
    with open(filename, "rb") as fh:
        data = fh.read()
    self.catalog_load(data)


def _enable_auto_save(self, filename: str) -> None:
    """Activate automatic catalog persistence."""
    directory = os.path.dirname(filename)
    if directory:
        try:
            os.makedirs(directory, exist_ok=True)
        except OSError as exc:
            print(f"Warning: cannot create catalog directory {directory}: {exc}", file=sys.stderr)
            return

    self.catalog_file = filename
    self.auto_save_enabled = True

    # Load existing catalog if the file exists
    if os.path.isfile(filename):
        try:
            self.catalog_load_file(filename)
        except Exception as exc:
            print(f"Warning: could not load catalog {filename}: {exc}", file=sys.stderr)


def _auto_save(self) -> None:
    """Persist the catalog if auto-save is enabled."""
    if not self.auto_save_enabled:
        return
    try:
        self.catalog_save(self.catalog_file)
    except Exception:
        pass


# -- Serialization helpers --

def _entry_to_dict(entry: CatalogEntry) -> dict:
    result = {
        "name": entry.name,
        "stack": entry.stack,
        "description": entry.description,
        "tags": entry.tags,
        "version": entry.version,
    }
    if entry.code:
        result["code"] = entry.code
    if entry.depends:
        result["depends"] = entry.depends
    if entry.author:
        result["author"] = entry.author
    if entry.created:
        result["created"] = entry.created
    if entry.updated_at:
        result["updated_at"] = entry.updated_at
    if entry.test_in:
        result["test_in"] = entry.test_in
    if entry.test_out:
        result["test_out"] = entry.test_out
    if entry.history:
        result["history"] = [
            {
                "version": hist.version,
                "code": hist.code,
                "author": hist.author,
                "timestamp": hist.timestamp,
            }
            for hist in entry.history
        ]
    return result


def _dict_to_entry(data: dict) -> CatalogEntry:
    history = []
    for hist_data in data.get("history", []):
        history.append(CatalogVersion(
            version=hist_data.get("version", 0),
            code=hist_data.get("code", ""),
            author=hist_data.get("author", ""),
            timestamp=hist_data.get("timestamp", ""),
        ))

    return CatalogEntry(
        name=data.get("name", ""),
        code=data.get("code", ""),
        stack=data.get("stack", ""),
        description=data.get("description", ""),
        tags=data.get("tags", []),
        depends=data.get("depends", []),
        author=data.get("author", ""),
        created=data.get("created", ""),
        test_in=data.get("test_in", ""),
        test_out=data.get("test_out", ""),
        version=data.get("version", 0),
        updated_at=data.get("updated_at", ""),
        history=history,
    )


# -- Monkey-patch methods onto VM --

VM.set_catalog_entry = _set_catalog_entry
VM.get_catalog_entry = _get_catalog_entry
VM.search_by_tag = _search_by_tag
VM.search_by_name = _search_by_name
VM.search_fuzzy = _search_fuzzy
VM.all_catalog_entries = _all_catalog_entries
VM.catalog_dump = _catalog_dump
VM.catalog_load = _catalog_load
VM.catalog_save = _catalog_save
VM.catalog_load_file = _catalog_load_file
VM.enable_auto_save = _enable_auto_save
VM._auto_save = _auto_save
