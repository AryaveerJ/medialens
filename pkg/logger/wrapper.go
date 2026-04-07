package logger

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// LogEntry represents a structured log entry
type LogEntry struct {
	Level     string                 `json:"level"`
	Timestamp string                 `json:"timestamp"`
	FilePath  string                 `json:"file_path"`
	Message  string                 `json:"message"`
	Meta     map[string]interface{} `json:"meta"`
}

// LoggerWrapper wraps zap.Logger to provide custom JSON formatting
type LoggerWrapper struct {
	logger *zap.Logger
	writer zapcore.WriteSyncer
}

// NewLoggerWrapper creates a new logger wrapper
func NewLoggerWrapper(logger *zap.Logger, writer zapcore.WriteSyncer) *LoggerWrapper {
	return &LoggerWrapper{
		logger: logger,
		writer: writer,
	}
}

// getCallerInfo extracts file path and line number from the call stack
func getCallerInfo(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown:0"
	}
	// Extract just the filename and line number
	parts := strings.Split(file, "/")
	if len(parts) > 0 {
		filename := parts[len(parts)-1]
		return fmt.Sprintf("%s:%d", filename, line)
	}
	return fmt.Sprintf("%s:%d", file, line)
}

// formatLog formats a log entry as JSON
func (lw *LoggerWrapper) formatLog(level string, msg string, fields []zap.Field) {
	entry := LogEntry{
		Level:     strings.ToUpper(level),
		Timestamp: time.Now().Format(time.RFC3339),
		FilePath:  getCallerInfo(5), // Skip wrapper, zap, and our own calls
		Message:   msg,
		Meta:      make(map[string]interface{}),
	}

	// Convert zap fields to meta map
	for _, field := range fields {
		switch field.Type {
		case zapcore.StringType:
			entry.Meta[field.Key] = field.String
		case zapcore.Int64Type:
			entry.Meta[field.Key] = field.Integer
		case zapcore.Int32Type:
			entry.Meta[field.Key] = int32(field.Integer)
		case zapcore.Uint64Type:
			entry.Meta[field.Key] = uint64(field.Integer)
		case zapcore.Uint32Type:
			entry.Meta[field.Key] = uint32(field.Integer)
		case zapcore.Float64Type:
			if f, ok := field.Interface.(float64); ok {
				entry.Meta[field.Key] = f
			}
		case zapcore.Float32Type:
			if f, ok := field.Interface.(float32); ok {
				entry.Meta[field.Key] = f
			}
		case zapcore.BoolType:
			entry.Meta[field.Key] = field.Integer == 1
		case zapcore.ErrorType:
			if field.Interface != nil {
				if err, ok := field.Interface.(error); ok {
					entry.Meta[field.Key] = err.Error()
				} else {
					entry.Meta[field.Key] = field.Interface
				}
			}
		default:
			if field.Interface != nil {
				entry.Meta[field.Key] = field.Interface
			}
		}
	}

	// Marshal to JSON
	data, err := json.Marshal(entry)
	if err != nil {
		// Fallback to raw zap logger if JSON marshaling fails
		lw.logger.Info(msg, fields...)
		return
	}

	// Write JSON with newline
	data = append(data, '\n')
	lw.writer.Write(data)
}

// Info logs an info message
func (lw *LoggerWrapper) Info(msg string, fields ...zap.Field) {
	lw.formatLog("info", msg, fields)
}

// Debug logs a debug message
func (lw *LoggerWrapper) Debug(msg string, fields ...zap.Field) {
	lw.formatLog("debug", msg, fields)
}

// Warn logs a warning message
func (lw *LoggerWrapper) Warn(msg string, fields ...zap.Field) {
	lw.formatLog("warn", msg, fields)
}

// Error logs an error message
func (lw *LoggerWrapper) Error(msg string, fields ...zap.Field) {
	lw.formatLog("error", msg, fields)
}

// Sync flushes any buffered log entries
func (lw *LoggerWrapper) Sync() error {
	return lw.writer.Sync()
}
