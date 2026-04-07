# Feature: Segment Downloader

## Purpose
Implement HTTP segment downloader with retry logic, timeout handling, and temp file management for downloading media segments.

## Dependencies
- Stage 2: Core Models and Types

## Implementation Details

### Files to Create
- `pkg/downloader/downloader.go` - HTTP segment downloader
- `pkg/downloader/pool.go` - Connection pooling (optional for now)

### Features
- HTTP GET with timeout
- Retry logic with exponential backoff
- Temp file creation and cleanup
- Error handling

## Test Plan
- Unit tests with mock HTTP server
- Test retry logic
- Test timeout handling
- Test temp file cleanup

## Acceptance Criteria
- [ ] Can download segments via HTTP
- [ ] Retry logic works
- [ ] Timeout handling works
- [ ] Temp files are cleaned up
- [ ] Unit tests with >80% coverage
