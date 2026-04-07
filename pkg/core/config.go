package core

// ModuleConfig holds module-specific configuration
type ModuleConfig struct {
	// Enabled indicates whether the module should be executed
	Enabled bool `yaml:"enabled" json:"enabled"`

	// WorkerCount is the number of worker goroutines for this module
	WorkerCount int `yaml:"worker_count" json:"worker_count"`

	// Options contains module-specific configuration options
	Options map[string]interface{} `yaml:"options" json:"options"`
}
