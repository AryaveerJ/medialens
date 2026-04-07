package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Load loads configuration from file
func Load(configPath string) (*Config, error) {
	viper.SetConfigType("yaml")

	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	}

	viper.SetEnvPrefix("MEDIALENS")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; use defaults
			return Default(), nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

// Default returns default configuration
func Default() *Config {
	return &Config{
		Global: GlobalConfig{
			WorkerCount: 16,
			Timeout:     "10m",
			MaxRetries:  3,
			RetryBackoff: "2s",
			RateLimit:   0,
		},
		MediaInfo: MediaInfoConfig{
			BinaryPath:   "",
			Timeout:      "5s",
			OutputFormat: "JSON",
		},
		Modules: map[string]ModuleConfig{
			"caption_analyzer": {
				Enabled:     true,
				WorkerCount: 16,
				Options: map[string]interface{}{
					"detect_cea608": true,
					"detect_cea708": true,
				},
			},
		},
		Output: OutputConfig{
			Format:              "json",
			Path:                "./reports",
			FilenameTemplate:    "{{.timestamp}}_{{.input_hash}}_analysis.json",
			PrettyPrint:         true,
			IncludeSegmentDetails: true,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
	}
}

// Save saves configuration to file
func Save(cfg *Config, path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}
