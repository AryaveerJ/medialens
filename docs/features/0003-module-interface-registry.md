# Feature: Module Interface and Registry

## Purpose
Define the AnalysisModule interface that all analysis modules must implement, and create a registry system for module registration and discovery.

## Dependencies
- Stage 2: Core Models and Types

## Implementation Details

### Files to Create
- `pkg/core/module.go` - AnalysisModule interface definition
- `pkg/core/config.go` - ModuleConfig structure
- `pkg/core/registry.go` - Module registry with registration
- `pkg/core/types.go` - Common types (ModuleReport, etc.)

### AnalysisModule Interface
```go
type AnalysisModule interface {
    Name() string
    Description() string
    Initialize(config ModuleConfig) error
    AnalyzeSegment(ctx context.Context, segment *Segment) (interface{}, error)
    AggregateResults(results []interface{}) (interface{}, error)
    GenerateReport(aggregated interface{}) (ModuleReport, error)
    Cleanup() error
}
```

### ModuleConfig
```go
type ModuleConfig struct {
    Enabled     bool
    WorkerCount int
    Options     map[string]interface{}
}
```

### ModuleReport
```go
type ModuleReport struct {
    ModuleName    string
    ModuleVersion string
    Status        string
    ProcessingTimeMs int64
    Data          interface{}
}
```

### Registry
- RegisterModule(name, factory)
- GetModule(name) -> AnalysisModule
- ListModules() -> []string

## Test Plan

### Unit Tests
1. Test interface compliance
2. Test registry registration
3. Test module lookup
4. Test error handling (duplicate registration, missing module)
5. Test ListModules()

### Acceptance Criteria
- [ ] AnalysisModule interface defined
- [ ] ModuleConfig structure created
- [ ] Registry implemented with registration/lookup
- [ ] Unit tests with >80% coverage
- [ ] Error handling for edge cases

## Example Output

```go
// Register a module
core.RegisterModule("test-module", func() core.AnalysisModule {
    return &TestModule{}
})

// Get a module
module, err := core.GetModule("test-module")
assert.NoError(t, err)
assert.Equal(t, "test-module", module.Name())
```
