package core

import (
	"fmt"
	"sync"
)

var (
	moduleRegistry = make(map[string]func() AnalysisModule)
	registryMu     sync.RWMutex
)

// RegisterModule registers an analysis module factory
// This should be called during package initialization (init function)
func RegisterModule(name string, factory func() AnalysisModule) {
	registryMu.Lock()
	defer registryMu.Unlock()

	if _, exists := moduleRegistry[name]; exists {
		panic(fmt.Sprintf("module already registered: %s", name))
	}

	moduleRegistry[name] = factory
}

// GetModule creates a new instance of a registered module
func GetModule(name string) (AnalysisModule, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()

	factory, exists := moduleRegistry[name]
	if !exists {
		return nil, fmt.Errorf("module not found: %s", name)
	}

	return factory(), nil
}

// ListModules returns all registered module names
func ListModules() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()

	modules := make([]string, 0, len(moduleRegistry))
	for name := range moduleRegistry {
		modules = append(modules, name)
	}

	return modules
}

// IsModuleRegistered checks if a module is registered
func IsModuleRegistered(name string) bool {
	registryMu.RLock()
	defer registryMu.RUnlock()

	_, exists := moduleRegistry[name]
	return exists
}
