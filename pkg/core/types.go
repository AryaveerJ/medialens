package core

// ModuleReport represents the output from an analysis module
type ModuleReport struct {
	// ModuleName is the identifier of the module
	ModuleName string `json:"module_name"`

	// ModuleVersion is the version of the module
	ModuleVersion string `json:"module_version"`

	// Status indicates the execution status (e.g., "completed", "failed")
	Status string `json:"status"`

	// ProcessingTimeMs is the time taken to process in milliseconds
	ProcessingTimeMs int64 `json:"processing_time_ms"`

	// Data contains the module-specific analysis results
	Data interface{} `json:"data"`
}
