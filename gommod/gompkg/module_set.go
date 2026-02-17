package gompkg

import (
	"fmt"
)

// ModuleSet represents a collection of Modules Gomion knows about,
// along with internal indexes for dependency reasoning.
type ModuleSet struct {
	Modules []*Module

	// byPath provides fast lookup by ModulePath
	byPath map[ModulePath]*Module
}

// NewModuleSet creates a new ModuleSet
func NewModuleSet() *ModuleSet {
	return &ModuleSet{
		Modules: make([]*Module, 0),
		byPath:  make(map[ModulePath]*Module),
	}
}

// Add adds a module to the set
func (ms *ModuleSet) Add(m *Module) {
	ms.Modules = append(ms.Modules, m)
	ms.byPath[m.ModulePath] = m
}

// Get returns a module by its module path
func (ms *ModuleSet) Get(modulePath ModulePath) (*Module, bool) {
	m, ok := ms.byPath[modulePath]
	return m, ok
}

// OrderModules returns all modules in the set in a dependency-safe order.
//
// For any module M in the returned slice, all modules whose ModulePath is in
// M.Requires appear earlier in the slice.
func (ms *ModuleSet) OrderModules() (ordered []*Module, err error) {
	var remaining map[ModulePath]*Module
	var inDegree map[ModulePath]int
	var modulePath ModulePath
	var module *Module
	var depPath ModulePath
	var ready []*Module
	var current *Module
	var dependent *Module

	// Build working map and in-degree counts
	remaining = make(map[ModulePath]*Module)
	inDegree = make(map[ModulePath]int)

	for _, module = range ms.Modules {
		modulePath = module.ModulePath
		remaining[modulePath] = module
		inDegree[modulePath] = 0
	}

	// Count dependencies
	for _, module = range ms.Modules {
		for _, depPath = range module.Requires {
			// Only count dependencies that are in our module set
			if _, ok := remaining[depPath]; ok {
				inDegree[module.ModulePath]++
			}
		}
	}

	// Find modules with no dependencies
	ready = make([]*Module, 0)
	for modulePath, module = range remaining {
		if inDegree[modulePath] == 0 {
			ready = append(ready, module)
		}
	}

	// Process modules in dependency order
	ordered = make([]*Module, 0, len(ms.Modules))

	for len(ready) > 0 {
		// Take the first ready module
		current = ready[0]
		ready = ready[1:]

		// Add to ordered list
		ordered = append(ordered, current)

		// Remove from remaining
		delete(remaining, current.ModulePath)

		// Decrease in-degree for dependents
		for _, dependent = range ms.Modules {
			// Check if dependent requires current
			for _, depPath = range dependent.Requires {
				if depPath == current.ModulePath {
					inDegree[dependent.ModulePath]--
					// If dependent now has no unresolved dependencies, add to ready
					if inDegree[dependent.ModulePath] == 0 {
						if _, stillRemaining := remaining[dependent.ModulePath]; stillRemaining {
							ready = append(ready, dependent)
						}
					}
					break
				}
			}
		}
	}

	// Check for cycles
	if len(remaining) > 0 {
		var cycle []ModulePath
		for modulePath = range remaining {
			cycle = append(cycle, modulePath)
		}
		err = fmt.Errorf("dependency cycle detected among modules: %s", ModulePaths(cycle).Join(", "))
		ordered = nil
		goto end
	}

end:
	return ordered, err
}
