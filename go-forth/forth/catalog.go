package forth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SetCatalogEntry adds or updates a catalog entry with version tracking
func (vm *VM) SetCatalogEntry(entry *CatalogEntry) {
	now := time.Now().Format(time.RFC3339)
	key := strings.ToUpper(entry.Name)

	vm.mu.Lock()
	if existing, found := vm.Catalog[key]; found {
		// Save previous version to history
		historyEntry := CatalogVersion{
			Version:   existing.Version,
			Code:      existing.Code,
			Author:    existing.Author,
			Timestamp: existing.UpdatedAt,
		}
		if historyEntry.Timestamp == "" {
			historyEntry.Timestamp = existing.Created
		}
		entry.History = append(existing.History, historyEntry)
		entry.Version = existing.Version + 1
		// Preserve original created timestamp
		if entry.Created == "" {
			entry.Created = existing.Created
		}
	} else {
		// New entry
		entry.Version = 1
		if entry.Created == "" {
			entry.Created = now
		}
	}
	entry.UpdatedAt = now
	vm.Catalog[key] = entry
	vm.mu.Unlock()
	vm.autoSave()
}

// GetCatalogEntry retrieves a catalog entry
func (vm *VM) GetCatalogEntry(name string) *CatalogEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.Catalog[strings.ToUpper(name)]
}

// SearchByTag returns all words matching a tag
func (vm *VM) SearchByTag(tag string) []*CatalogEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	tag = strings.ToLower(tag)
	var results []*CatalogEntry
	for _, entry := range vm.Catalog {
		for _, entryTag := range entry.Tags {
			if strings.ToLower(entryTag) == tag {
				results = append(results, entry)
				break
			}
		}
	}
	return results
}

// SearchByName returns all entries where the name contains the substring (case-insensitive)
func (vm *VM) SearchByName(substring string) []*CatalogEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	substring = strings.ToUpper(substring)
	var results []*CatalogEntry
	for _, entry := range vm.Catalog {
		if strings.Contains(strings.ToUpper(entry.Name), substring) {
			results = append(results, entry)
		}
	}
	return results
}

// SearchFuzzy searches catalog by name, tags, and description (case-insensitive)
// Returns results scored by relevance: name match > tag match > description match
func (vm *VM) SearchFuzzy(query string) []*CatalogEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	query = strings.ToLower(query)
	words := strings.Fields(query)

	type scored struct {
		entry *CatalogEntry
		score int
	}
	var hits []scored

	for _, entry := range vm.Catalog {
		score := 0
		nameLower := strings.ToLower(entry.Name)
		descLower := strings.ToLower(entry.Description)

		for _, word := range words {
			if nameLower == word {
				score += 100
			} else if strings.Contains(nameLower, word) {
				score += 50
			}
			for _, tag := range entry.Tags {
				if strings.ToLower(tag) == word {
					score += 30
				} else if strings.Contains(strings.ToLower(tag), word) {
					score += 15
				}
			}
			if strings.Contains(descLower, word) {
				score += 10
			}
			if strings.Contains(strings.ToLower(entry.Stack), word) {
				score += 5
			}
		}

		if score > 0 {
			hits = append(hits, scored{entry, score})
		}
	}

	for i := 0; i < len(hits); i++ {
		for j := i + 1; j < len(hits); j++ {
			if hits[j].score > hits[i].score {
				hits[i], hits[j] = hits[j], hits[i]
			}
		}
	}

	results := make([]*CatalogEntry, len(hits))
	for i, hit := range hits {
		results[i] = hit.entry
	}
	return results
}

// AllCatalogEntries returns the full catalog
func (vm *VM) AllCatalogEntries() []*CatalogEntry {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	entries := make([]*CatalogEntry, 0, len(vm.Catalog))
	for _, entry := range vm.Catalog {
		entries = append(entries, entry)
	}
	return entries
}

// CatalogDump exports the catalog as JSON
func (vm *VM) CatalogDump() ([]byte, error) {
	entries := vm.AllCatalogEntries()
	return json.MarshalIndent(map[string]interface{}{
		"version":    "1.0",
		"exported":   time.Now().Format(time.RFC3339),
		"word_count": len(entries),
		"words":      entries,
	}, "", "  ")
}

// CatalogLoad imports a catalog from JSON
func (vm *VM) CatalogLoad(data []byte) error {
	var dump struct {
		Words []*CatalogEntry `json:"words"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		return err
	}
	for _, entry := range dump.Words {
		vm.SetCatalogEntry(entry)
		// Eval the code to define the word — but skip builtin words
		// (those come from core.fth and modules, reloading them causes issues
		// with IMMEDIATE words and compile-time stack manipulation)
		if entry.Code != "" && entry.Author != "forth" {
			vm.Eval(entry.Code)
		}
	}
	return nil
}

// CatalogSave saves the catalog to a file
func (vm *VM) CatalogSave(filename string) error {
	data, err := vm.CatalogDump()
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// CatalogLoadFile loads a catalog from a file
func (vm *VM) CatalogLoadFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return vm.CatalogLoad(data)
}

// EnableAutoSave activates automatic catalog persistence
func (vm *VM) EnableAutoSave(filename string) {
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: cannot create catalog directory %s: %v\n", dir, err)
		return
	}

	vm.CatalogFile = filename
	vm.autoSaveEnabled = true

	// Load existing catalog if the file exists
	if _, err := os.Stat(filename); err == nil {
		if err := vm.CatalogLoadFile(filename); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not load catalog %s: %v\n", filename, err)
		}
	}
}

// autoSave persists the catalog if auto-save is enabled
func (vm *VM) autoSave() {
	if !vm.autoSaveEnabled {
		return
	}
	_ = vm.CatalogSave(vm.CatalogFile)
}
