package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// global logger instance
	log *zap.Logger
	// global logger wrapper for JSON formatting
	wrapper *LoggerWrapper
)

// Init initializes the global logger based on configuration
func Init(level string, format string, output string) error {
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	var writeSyncer zapcore.WriteSyncer
	switch output {
	case "stderr":
		writeSyncer = zapcore.AddSync(os.Stderr)
	case "stdout":
		writeSyncer = zapcore.AddSync(os.Stdout)
	default:
		// File output
		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return err
		}
		writeSyncer = zapcore.AddSync(file)
	}

	if format == "json" {
		// Use custom JSON wrapper for structured logging
		// Create a minimal zap logger for internal use (for error handling)
		encoderConfig := zap.NewProductionEncoderConfig()
		encoder := zapcore.NewJSONEncoder(encoderConfig)
		core := zapcore.NewCore(encoder, writeSyncer, zapLevel)
		log = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
		
		// Create wrapper for custom JSON format
		wrapper = NewLoggerWrapper(log, writeSyncer)
	} else {
		// Use standard zap console encoder for text format
		encoderConfig := zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder := zapcore.NewConsoleEncoder(encoderConfig)
		core := zapcore.NewCore(encoder, writeSyncer, zapLevel)
		log = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
		wrapper = nil // No wrapper for text format
	}

	return nil
}

// Get returns the global logger instance (for backward compatibility)
// Note: When JSON format is enabled, use Info/Debug/Warn/Error functions instead
// to get custom JSON formatting
func Get() *zap.Logger {
	if log == nil {
		// Initialize with defaults if not initialized
		Init("info", "text", "stdout")
	}
	return log
}

// GetWrapper returns the logger wrapper if JSON format is enabled, otherwise returns nil
func GetWrapper() *LoggerWrapper {
	return wrapper
}

// Info logs an info message using the wrapper if available, otherwise uses zap directly
func Info(msg string, fields ...zap.Field) {
	if wrapper != nil {
		wrapper.Info(msg, fields...)
	} else {
		log.Info(msg, fields...)
	}
}

// Debug logs a debug message using the wrapper if available, otherwise uses zap directly
func Debug(msg string, fields ...zap.Field) {
	if wrapper != nil {
		wrapper.Debug(msg, fields...)
	} else {
		log.Debug(msg, fields...)
	}
}

// Warn logs a warning message using the wrapper if available, otherwise uses zap directly
func Warn(msg string, fields ...zap.Field) {
	if wrapper != nil {
		wrapper.Warn(msg, fields...)
	} else {
		log.Warn(msg, fields...)
	}
}

// Error logs an error message using the wrapper if available, otherwise uses zap directly
func Error(msg string, fields ...zap.Field) {
	if wrapper != nil {
		wrapper.Error(msg, fields...)
	} else {
		log.Error(msg, fields...)
	}
}

// Sync flushes any buffered log entries
func Sync() error {
	if log != nil {
		return log.Sync()
	}
	return nil
}
