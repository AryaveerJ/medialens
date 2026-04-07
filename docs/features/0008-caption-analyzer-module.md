# Feature: Caption Analyzer Module

## Purpose
Implement the closed caption analysis module that detects CEA-608/708 captions in video segments using MediaInfo.

## Dependencies
- Stage 3: Module Interface and Registry
- Stage 4: MediaInfo Client Wrapper

## Implementation Details

### Files to Create
- `pkg/modules/caption/module.go` - Implements AnalysisModule interface
- `pkg/modules/caption/cc_detector.go` - Closed caption detection logic
- `pkg/modules/caption/types.go` - Module-specific types

### Features
- Implements AnalysisModule interface
- Uses MediaInfo client for caption detection
- Tracks presence/absence by MSQ
- Aggregates results across segments
- Generates module report

## Test Plan
- Test CEA-608 detection
- Test CEA-708 detection
- Test MSQ tracking
- Test result aggregation
- Test module registration

## Acceptance Criteria
- [ ] Module implements AnalysisModule interface
- [ ] Caption detection works
- [ ] Results are aggregated correctly
- [ ] Module is registered
- [ ] Unit tests with >80% coverage
