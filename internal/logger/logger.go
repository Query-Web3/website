package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger interface defines logging operations
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	With(fields ...Field) Logger
}

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// ZapLogger implements Logger interface using zap
type ZapLogger struct {
	logger *zap.Logger
}

// NewZapLogger creates a new zap logger instance
func NewZapLogger(level string, development bool) (*ZapLogger, error) {
	var zapLevel zapcore.Level
	switch strings.ToLower(level) {
	case "debug":
		zapLevel = zap.DebugLevel
	case "info":
		zapLevel = zap.InfoLevel
	case "warn":
		zapLevel = zap.WarnLevel
	case "error":
		zapLevel = zap.ErrorLevel
	default:
		zapLevel = zap.InfoLevel
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var core zapcore.Core
	if development {
		core = zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			zapLevel,
		)
	} else {
		core = zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			zapLevel,
		)
	}

	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	return &ZapLogger{logger: logger}, nil
}

// Debug logs a debug message
func (z *ZapLogger) Debug(msg string, fields ...Field) {
	z.logger.Debug(msg, z.convertFields(fields)...)
}

// Info logs an info message
func (z *ZapLogger) Info(msg string, fields ...Field) {
	z.logger.Info(msg, z.convertFields(fields)...)
}

// Warn logs a warning message
func (z *ZapLogger) Warn(msg string, fields ...Field) {
	z.logger.Warn(msg, z.convertFields(fields)...)
}

// Error logs an error message
func (z *ZapLogger) Error(msg string, fields ...Field) {
	z.logger.Error(msg, z.convertFields(fields)...)
}

// Fatal logs a fatal message and exits
func (z *ZapLogger) Fatal(msg string, fields ...Field) {
	z.logger.Fatal(msg, z.convertFields(fields)...)
}

// With creates a new logger with additional fields
func (z *ZapLogger) With(fields ...Field) Logger {
	return &ZapLogger{
		logger: z.logger.With(z.convertFields(fields)...),
	}
}

// convertFields converts custom fields to zap fields
func (z *ZapLogger) convertFields(fields []Field) []zap.Field {
	zapFields := make([]zap.Field, len(fields))
	for i, field := range fields {
		zapFields[i] = zap.Any(field.Key, field.Value)
	}
	return zapFields
}

// Close closes the logger
func (z *ZapLogger) Close() error {
	return z.logger.Sync()
}

// ConsoleLogger implements Logger interface for simple console output
type ConsoleLogger struct {
	level string
}

// NewConsoleLogger creates a new console logger
func NewConsoleLogger(level string) *ConsoleLogger {
	return &ConsoleLogger{level: level}
}

// Debug logs a debug message
func (c *ConsoleLogger) Debug(msg string, fields ...Field) {
	if c.shouldLog("debug") {
		c.log("DEBUG", msg, fields)
	}
}

// Info logs an info message
func (c *ConsoleLogger) Info(msg string, fields ...Field) {
	if c.shouldLog("info") {
		c.log("INFO", msg, fields)
	}
}

// Warn logs a warning message
func (c *ConsoleLogger) Warn(msg string, fields ...Field) {
	if c.shouldLog("warn") {
		c.log("WARN", msg, fields)
	}
}

// Error logs an error message
func (c *ConsoleLogger) Error(msg string, fields ...Field) {
	if c.shouldLog("error") {
		c.log("ERROR", msg, fields)
	}
}

// Fatal logs a fatal message and exits
func (c *ConsoleLogger) Fatal(msg string, fields ...Field) {
	c.log("FATAL", msg, fields)
	os.Exit(1)
}

// With creates a new logger with additional fields
func (c *ConsoleLogger) With(fields ...Field) Logger {
	// For console logger, we don't support field persistence
	return c
}

// shouldLog checks if the message should be logged based on level
func (c *ConsoleLogger) shouldLog(level string) bool {
	levels := map[string]int{
		"debug": 4,
		"info":  3,
		"warn":  2,
		"error": 1,
		"fatal": 0,
	}

	currentLevel, ok := levels[strings.ToLower(c.level)]
	if !ok {
		currentLevel = 3 // Default to info
	}

	msgLevel, ok := levels[strings.ToLower(level)]
	if !ok {
		return true
	}

	return msgLevel <= currentLevel
}

// log outputs the log message to console
func (c *ConsoleLogger) log(level, msg string, fields []Field) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	caller := c.getCaller()

	// Build log entry
	entry := map[string]interface{}{
		"timestamp": timestamp,
		"level":     level,
		"message":   msg,
		"caller":    caller,
	}

	// Add fields
	for _, field := range fields {
		entry[field.Key] = field.Value
	}

	// Convert to JSON for consistent output
	jsonData, err := json.Marshal(entry)
	if err != nil {
		fmt.Printf("%s [ERROR] Failed to marshal log entry: %v\n", timestamp, err)
		return
	}

	fmt.Println(string(jsonData))
}

// getCaller returns the caller information
func (c *ConsoleLogger) getCaller() string {
	// Skip 4 callers: getCaller -> log -> public method (Debug/Info/etc) -> actual caller
	pc, file, line, ok := runtime.Caller(4)
	if !ok {
		return "unknown"
	}

	funcName := runtime.FuncForPC(pc).Name()
	// Extract just the function name without package path
	if idx := strings.LastIndex(funcName, "/"); idx != -1 {
		funcName = funcName[idx+1:]
	}

	return fmt.Sprintf("%s:%d %s", file, line, funcName)
}

// NewField creates a new log field
func NewField(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Global logger instance
var globalLogger Logger

// Init initializes the global logger
func Init(level string, development bool) error {
	var err error
	if development {
		globalLogger, err = NewZapLogger(level, true)
	} else {
		globalLogger, err = NewZapLogger(level, false)
	}
	return err
}

// InitConsole initializes the global logger with console output
func InitConsole(level string) {
	globalLogger = NewConsoleLogger(level)
}

// Get returns the global logger
func Get() Logger {
	if globalLogger == nil {
		InitConsole("info")
	}
	return globalLogger
}

// Debug logs a debug message using global logger
func Debug(msg string, fields ...Field) {
	Get().Debug(msg, fields...)
}

// Info logs an info message using global logger
func Info(msg string, fields ...Field) {
	Get().Info(msg, fields...)
}

// Warn logs a warning message using global logger
func Warn(msg string, fields ...Field) {
	Get().Warn(msg, fields...)
}

// Error logs an error message using global logger
func Error(msg string, fields ...Field) {
	Get().Error(msg, fields...)
}

// Fatal logs a fatal message using global logger
func Fatal(msg string, fields ...Field) {
	Get().Fatal(msg, fields...)
}
