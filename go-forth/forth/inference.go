package forth

import (
	"fmt"
	"strings"
)

// Fact represents a subject-predicate-object triple
type Fact struct {
	Subject   string `json:"subject"`
	Predicate string `json:"predicate"`
	Object    string `json:"object"`
}

// RegisterInferencePrimitives adds inference/fact-store words to the VM
func RegisterInferencePrimitives(vm *VM) {
	// ASSERT ( object-str predicate-str subject-str -- )
	prim(vm, "ASSERT", func(vm *VM) {
		subjectIdx := vm.MustPop()
		predicateIdx := vm.MustPop()
		objectIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		subject, ok1 := vm.getString(subjectIdx)
		predicate, ok2 := vm.getString(predicateIdx)
		object, ok3 := vm.getString(objectIdx)
		if !ok1 || !ok2 || !ok3 {
			vm.Abort("invalid string reference")
			return
		}
		// Don't add duplicates
		for _, fact := range vm.Facts {
			if fact.Subject == subject && fact.Predicate == predicate && fact.Object == object {
				return
			}
		}
		vm.Facts = append(vm.Facts, Fact{
			Subject:   subject,
			Predicate: predicate,
			Object:    object,
		})
	})

	// RETRACT ( object-str predicate-str subject-str -- )
	prim(vm, "RETRACT", func(vm *VM) {
		subjectIdx := vm.MustPop()
		predicateIdx := vm.MustPop()
		objectIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		subject, ok1 := vm.getString(subjectIdx)
		predicate, ok2 := vm.getString(predicateIdx)
		object, ok3 := vm.getString(objectIdx)
		if !ok1 || !ok2 || !ok3 {
			vm.Abort("invalid string reference")
			return
		}
		for index := 0; index < len(vm.Facts); index++ {
			fact := vm.Facts[index]
			if fact.Subject == subject && fact.Predicate == predicate && fact.Object == object {
				vm.Facts = append(vm.Facts[:index], vm.Facts[index+1:]...)
				return
			}
		}
	})

	// QUERY? ( predicate-str subject-str -- result-str )
	prim(vm, "QUERY?", func(vm *VM) {
		subjectIdx := vm.MustPop()
		predicateIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		subject, ok1 := vm.getString(subjectIdx)
		predicate, ok2 := vm.getString(predicateIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		var results []string
		for _, fact := range vm.Facts {
			subjectMatch := subject == "*" || fact.Subject == subject
			predicateMatch := predicate == "*" || fact.Predicate == predicate
			if subjectMatch && predicateMatch {
				results = append(results, fact.Object)
			}
		}
		vm.Push(vm.storeString(strings.Join(results, "\n")))
	})

	// QUERY-SUBJECT? ( predicate-str object-str -- result-str )
	prim(vm, "QUERY-SUBJECT?", func(vm *VM) {
		objectIdx := vm.MustPop()
		predicateIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		predicate, ok1 := vm.getString(predicateIdx)
		object, ok2 := vm.getString(objectIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		var results []string
		for _, fact := range vm.Facts {
			predicateMatch := predicate == "*" || fact.Predicate == predicate
			objectMatch := object == "*" || fact.Object == object
			if predicateMatch && objectMatch {
				results = append(results, fact.Subject)
			}
		}
		vm.Push(vm.storeString(strings.Join(results, "\n")))
	})

	// FACT-COUNT ( -- n )
	prim(vm, "FACT-COUNT", func(vm *VM) {
		vm.Push(len(vm.Facts))
	})

	// FACTS. ( -- )
	prim(vm, "FACTS.", func(vm *VM) {
		for _, fact := range vm.Facts {
			vm.WriteString(fmt.Sprintf("%s %s %s\n", fact.Subject, fact.Predicate, fact.Object))
		}
	})

	// FACTS-CLEAR ( -- )
	prim(vm, "FACTS-CLEAR", func(vm *VM) {
		vm.Facts = vm.Facts[:0]
	})

	// Catalog entries for inference
	inferenceEntries := map[string][2]string{
		"ASSERT":         {"( object-str predicate-str subject-str -- )", "Add a fact triple (no duplicates)"},
		"RETRACT":        {"( object-str predicate-str subject-str -- )", "Remove a fact triple"},
		"QUERY?":         {"( predicate-str subject-str -- result-str )", "Find objects matching subject+predicate (* = wildcard)"},
		"QUERY-SUBJECT?": {"( predicate-str object-str -- result-str )", "Find subjects matching predicate+object (* = wildcard)"},
		"FACT-COUNT":     {"( -- n )", "Number of stored facts"},
		"FACTS.":         {"( -- )", "Print all facts"},
		"FACTS-CLEAR":    {"( -- )", "Clear all facts"},
	}
	for name, info := range inferenceEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "inference"},
		})
	}
}
