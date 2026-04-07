package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/AryaveerJ/medialens/internal/config"
	"github.com/AryaveerJ/medialens/pkg/core"
	"github.com/AryaveerJ/medialens/pkg/logger"
	_ "github.com/AryaveerJ/medialens/pkg/modules/caption" // Register caption module
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var (
	version = "1.0.0"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		logger.Error("command failed", zap.Error(err))
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:     "medialens",
	Short:   "MediaLens - Streaming Media Analysis Tool",
	Long:    "MediaLens analyzes HLS/DASH streams for closed captions and other metadata.",
	Version: version,
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze an HLS stream",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		url, _ := cmd.Flags().GetString("url")
		if url == "" {
			return fmt.Errorf("--url is required")
		}

		cfgPath, _ := cmd.Flags().GetString("config")
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		// Initialize logger
		if err := logger.Init(cfg.Logging.Level, cfg.Logging.Format, cfg.Logging.Output); err != nil {
			return fmt.Errorf("failed to initialize logger: %w", err)
		}
		defer logger.Sync()

		logger.Info("MediaLens starting",
			zap.String("version", version),
			zap.String("url", url),
		)

		// Create engine
		engine := core.NewEngine()

		// Enable modules from config
		for name, moduleCfg := range cfg.Modules {
			if moduleCfg.Enabled {
				logger.Info("enabling module", zap.String("module", name))
				if err := engine.EnableModule(name); err != nil {
					logger.Error("failed to enable module",
						zap.String("module", name),
						zap.Error(err),
					)
					return fmt.Errorf("failed to enable module %s: %w", name, err)
				}
			}
		}

		// Analyze
		ctx := context.Background()
		logger.Info("starting analysis", zap.String("url", url))
		report, err := engine.Analyze(ctx, url)
		if err != nil {
			logger.Error("analysis failed", zap.Error(err))
			return fmt.Errorf("analysis failed: %w", err)
		}

		// Output
		outputPath, _ := cmd.Flags().GetString("output")
		if outputPath == "" {
			outputPath = "report.json"
		}

		logger.Info("generating report", zap.String("output", outputPath))
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			logger.Error("failed to marshal report", zap.Error(err))
			return fmt.Errorf("failed to marshal report: %w", err)
		}

		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			logger.Error("failed to write report", zap.Error(err))
			return fmt.Errorf("failed to write report: %w", err)
		}

		logger.Info("analysis complete",
			zap.String("output", outputPath),
			zap.Int64("processing_time_ms", report.AnalysisMetadata.ProcessingTimeMs),
		)

		return nil
	},
}

var modulesCmd = &cobra.Command{
	Use:   "modules",
	Short: "Module management commands",
}

var modulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available modules",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Initialize logger with defaults
		logger.Init("info", "text", "stdout")
		defer logger.Sync()

		modules := core.ListModules()
		logger.Info("listing available modules", zap.Int("count", len(modules)))
		for _, name := range modules {
			fmt.Println(name)
		}
		return nil
	},
}

var modulesInfoCmd = &cobra.Command{
	Use:   "info [module]",
	Short: "Show module information",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Initialize logger with defaults
		logger.Init("info", "text", "stdout")
		defer logger.Sync()

		logger.Debug("getting module info", zap.String("module", args[0]))

		module, err := core.GetModule(args[0])
		if err != nil {
			logger.Error("module not found", zap.String("module", args[0]), zap.Error(err))
			return err
		}

		fmt.Printf("Name: %s\n", module.Name())
		fmt.Printf("Description: %s\n", module.Description())
		return nil
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		// Initialize logger with defaults
		logger.Init("info", "text", "stdout")
		defer logger.Sync()

		logger.Info("version", zap.String("version", version))
		fmt.Printf("MediaLens version %s\n", version)
	},
}

func init() {
	analyzeCmd.Flags().StringP("url", "u", "", "HLS master playlist URL (required)")
	analyzeCmd.Flags().StringP("config", "c", "", "Configuration file path")
	analyzeCmd.Flags().StringP("output", "o", "report.json", "Output file path")
	analyzeCmd.Flags().IntP("workers", "w", 16, "Number of worker goroutines")

	modulesCmd.AddCommand(modulesListCmd)
	modulesCmd.AddCommand(modulesInfoCmd)

	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(modulesCmd)
	rootCmd.AddCommand(versionCmd)
}
