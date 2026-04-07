package config

// Config represents the application configuration
type Config struct {
	Global    GlobalConfig            `yaml:"global"`
	MediaInfo MediaInfoConfig         `yaml:"mediainfo"`
	Modules   map[string]ModuleConfig `yaml:"modules"`
	Output    OutputConfig            `yaml:"output"`
	Logging   LoggingConfig           `yaml:"logging"`
}

// GlobalConfig holds global settings
type GlobalConfig struct {
	WorkerCount int    `yaml:"worker_count"`
	Timeout     string `yaml:"timeout"`
	MaxRetries  int    `yaml:"max_retries"`
	RetryBackoff string `yaml:"retry_backoff"`
	RateLimit   int    `yaml:"rate_limit"`
}

// MediaInfoConfig holds MediaInfo settings
type MediaInfoConfig struct {
	BinaryPath   string `yaml:"binary_path"`
	Timeout      string `yaml:"timeout"`
	OutputFormat string `yaml:"output_format"`
}

// ModuleConfig holds module-specific configuration
type ModuleConfig struct {
	Enabled     bool                   `yaml:"enabled"`
	WorkerCount int                    `yaml:"worker_count"`
	Options     map[string]interface{} `yaml:"options"`
}

// OutputConfig holds output settings
type OutputConfig struct {
	Format              string `yaml:"format"`
	Path                string `yaml:"path"`
	FilenameTemplate    string `yaml:"filename_template"`
	PrettyPrint         bool   `yaml:"pretty_print"`
	IncludeSegmentDetails bool `yaml:"include_segment_details"`
}

// LoggingConfig holds logging settings
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}
