# Feature: JSON Reporter

## Purpose
Implement JSON report generator that matches the schema defined in README.md.

## Dependencies
- Stage 9: Core Engine and Orchestrator

## Implementation Details

### Files to Create
- `pkg/reporter/reporter.go` - Reporter interface
- `pkg/reporter/json.go` - JSON report generator
- `pkg/reporter/types.go` - Report structures (already in models)

### Features
- Generate JSON matching schema
- Pretty print support
- File writing
- Schema validation

## Test Plan
- Test JSON generation
- Test schema compliance
- Test file writing

## Acceptance Criteria
- [ ] JSON output matches schema
- [ ] Pretty print works
- [ ] File writing works
- [ ] Unit tests with >80% coverage
