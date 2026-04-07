# Feature: CLI and Configuration

## Purpose
Implement command-line interface using cobra and configuration loading using viper.

## Dependencies
- Stage 9: Core Engine and Orchestrator

## Implementation Details

### Files to Create
- `cmd/medialens/main.go` - CLI entry point
- `internal/config/config.go` - Configuration structures
- `internal/config/loader.go` - YAML config loading

### Commands
- `medialens analyze --url <URL>` - Analyze stream
- `medialens modules list` - List available modules
- `medialens modules info <module>` - Show module info

## Test Plan
- Test CLI commands
- Test config loading
- Test flag parsing

## Acceptance Criteria
- [ ] CLI builds successfully
- [ ] Commands work
- [ ] Config loading works
- [ ] Tests pass
