package models

import "time"

// Report represents the complete analysis report
type Report struct {
	AnalysisMetadata AnalysisMetadata `json:"analysis_metadata"`
	Input            Input            `json:"input"`
	Variants         []VariantReport  `json:"variants"`
	Summary          Summary          `json:"summary"`
}

// ToolInfo represents information about a tool used in analysis
type ToolInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Path    string `json:"path"`
}

// AnalysisMetadata contains metadata about the analysis run
type AnalysisMetadata struct {
	// Tool information
	ToolName          string     `json:"tool_name"`
	ToolVersion       string     `json:"tool_version"`
	// Timing information
	AnalysisTimestamp time.Time  `json:"analysis_timestamp"`
	ProcessingTimeMs  int64      `json:"total_processing_time_ms"`
	// Configuration and tools
	Config            Config     `json:"config"`
	ToolsUsed         []ToolInfo `json:"tools_used,omitempty"`
}

// Config represents the configuration used for analysis
type Config struct {
	WorkerCount   int      `json:"worker_count"`
	Timeout       string   `json:"timeout"`
	EnabledModules []string `json:"enabled_modules"`
}

// Input represents the input stream information
type Input struct {
	URL            string `json:"url"`
	Type           string `json:"type"`
	DetectedFormat string `json:"detected_format"`
}

// VariantReport contains analysis results for a single variant
type VariantReport struct {
	// Basic variant information
	VariantID            string                 `json:"variant_id"`
	Bandwidth            uint32                 `json:"bandwidth"`
	Resolution           string                 `json:"resolution"`
	Codecs               string                 `json:"codecs"`
	// Playlist and timing information
	PlaylistURL          string                 `json:"playlist_url"`
	DurationSec          float64                `json:"duration_seconds"`
	SegmentCount         int                    `json:"segment_count"`
	// Closed caption information
	ClosedCaptionGroupID string                 `json:"closed_caption_group_id,omitempty"`
	ClosedCaptionInfo    *ClosedCaptionInfoContainer `json:"closed_caption_info,omitempty"`
	// Analysis results
	AnalysisResults      map[string]interface{} `json:"analysis_results"`
}

// Summary contains overall summary statistics
type Summary struct {
	// Variant counts
	TotalVariants    int                   `json:"total_variants"`
	// Module execution status
	ModulesExecuted  int                   `json:"modules_executed"`
	ModulesSucceeded int                   `json:"modules_succeeded"`
	ModulesFailed    int                   `json:"modules_failed"`
	OverallStatus    string                `json:"overall_status"`
	// Key findings
	KeyFindings      []map[string]interface{} `json:"key_findings"`
}
