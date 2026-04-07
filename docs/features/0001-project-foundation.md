# Feature: Project Foundation

## Purpose
Initialize the MediaLens project with proper Go module structure, directory layout, and dependencies. This establishes the foundation for all subsequent development.

## Dependencies
None - this is the first stage.

## Implementation Details

### Files to Create
- `go.mod` - Go module definition
- `.gitignore` - Git ignore patterns for Go projects
- Directory structure matching README.md specification

### Directory Structure
```
medialens/
├── cmd/
│   └── medialens/
├── pkg/
│   ├── core/
│   ├── parser/
│   │   └── hls/
│   ├── downloader/
│   ├── mediainfo/
│   ├── modules/
│   │   └── caption/
│   ├── reporter/
│   ├── models/
│   └── util/
├── internal/
│   ├── config/
│   └── version/
├── test/
│   ├── fixtures/
│   │   ├── hls/
│   │   └── mediainfo/
│   ├── integration/
│   └── unit/
├── config/
├── docs/
│   └── features/
├── scripts/
└── ai/
```

### Dependencies to Add
- `github.com/spf13/cobra` v1.8.0 - CLI framework
- `github.com/spf13/viper` v1.18.0 - Configuration management
- `gopkg.in/yaml.v3` v3.0.1 - YAML parsing
- `github.com/grafov/m3u8` v0.12.0 - HLS playlist parsing
- `go.uber.org/zap` v1.26.0 - Structured logging
- `github.com/stretchr/testify` v1.8.4 - Testing framework

## Test Plan

### Tests
1. Run `go mod tidy` - should succeed without errors
2. Run `go build ./...` - should succeed (no code yet, just structure)
3. Verify all directories exist
4. Verify `.gitignore` includes common Go patterns

### Acceptance Criteria
- [ ] `go.mod` exists with correct module path
- [ ] All required directories are created
- [ ] `.gitignore` file exists with Go patterns
- [ ] `go mod tidy` succeeds
- [ ] `go build ./...` succeeds

## Example Output

```bash
$ go mod tidy
go: finding module for package github.com/spf13/cobra
go: finding module for package github.com/grafov/m3u8
...

$ go build ./...
# (no output - success)

$ tree -L 2 -d
.
├── cmd
│   └── medialens
├── pkg
│   ├── core
│   ├── parser
│   └── ...
└── ...
```
