# Feature: Core Engine and Orchestrator

## Purpose
Implement the main analysis engine that orchestrates playlist parsing, segment extraction, and module execution using worker pools.

## Dependencies
- Stage 3: Module Interface and Registry
- Stage 5: HLS Playlist Parser
- Stage 6: Segment Downloader
- Stage 7: Worker Pool Utility
- Stage 8: Caption Analyzer Module

## Implementation Details

### Files to Create
- `pkg/core/engine.go` - Main analysis engine
- `pkg/core/orchestrator.go` - Module orchestration

### Features
- Parse master playlist
- Extract variants and segments
- Execute enabled modules
- Aggregate results
- Handle errors gracefully

## Test Plan
- Integration tests with fixture playlists
- Test end-to-end flow
- Test module orchestration
- Test error handling

## Acceptance Criteria
- [ ] Engine parses playlists
- [ ] Modules are executed
- [ ] Results are aggregated
- [ ] Integration tests pass
