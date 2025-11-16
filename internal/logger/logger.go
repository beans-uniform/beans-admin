package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"beans/admin/internal/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	// Global logger instance
	DefaultLogger *Logger
)

// Logger wraps zap logger with additional functionality
type Logger struct {
	*zap.SugaredLogger
}

func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{l.SugaredLogger.With(zap.Any(key, value))}
}

// LogConfig defines the configuration for the logger
// type LogConfig struct {
// 	// Log file directory
// 	FileDir string
// 	// Maximum size in megabytes of the log file before it gets rotated
// 	MaxSize int
// 	// Maximum number of old log files to retain
// 	MaxBackups int
// 	// Maximum number of days to retain old log files
// 	MaxAge int
// 	// Whether to compress old log files
// 	Compress bool
// 	// Minimum logging level
// 	Level string
// 	// Whether to also log to console
// 	EnableConsole bool
// 	//
// 	AppName string
// 	// Console encoder config
// 	ConsoleEncoderConfig string
// 	//
// 	CallerSkip int
// }

// projectRootCallerEncoder shows path relative to project root
func projectRootCallerEncoder(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	file := caller.File

	// Find the project root by looking for common markers
	projectMarkers := []string{
		"tx.com/admin",
		"go.mod",
		"cmd/",
		"internal/",
		"global/",
		"api/",
		"pkg/",
	}

	for _, marker := range projectMarkers {
		if idx := strings.Index(file, marker); idx != -1 {
			// Show path from project root
			relPath := file[idx:]
			relPath = filepath.ToSlash(relPath)
			enc.AppendString(relPath + ":" + strconv.Itoa(caller.Line))
			return
		}
	}

	// Fallback to filename:line
	parts := strings.Split(file, "/")
	if len(parts) > 0 {
		enc.AppendString(parts[len(parts)-1] + ":" + strconv.Itoa(caller.Line))
	} else {
		enc.AppendString(caller.String())
	}
}

// InitLogger initializes the global logger with the given configuration
func Init(config *config.LoggerConfig) error {
	var err error
	DefaultLogger, err = CreateLogger(config)
	return err
}

func CreateLogger(config *config.LoggerConfig) (*Logger, error) {
	var err error
	var log *Logger
	// Ensure log directory exists
	if err := os.MkdirAll(config.FileDir, 0755); err != nil {
		fmt.Println("Logger os.MkdirAll error:", err)
		return nil, err
	}

	fmt.Println("Logger config.FileDir", config.FileDir)

	// logPath := filepath.Join(config.FileDir, config.AppName + ".log")

	// Create rotatelogs logger
	// rotate file name: app.log.2024-01-15
	// writer, err := rotatelogs.New(
	// 	filepath.Join(config.FileDir, config.AppName+".log.%Y-%m-%d"),
	// 	rotatelogs.WithLinkName(logPath),                    // create symlink app.log -> app.log.2024-01-15
	// 	rotatelogs.WithMaxAge(time.Duration(config.MaxAge)*24*time.Hour),     // log retention time
	// 	rotatelogs.WithRotationTime(24*time.Hour),           // rotate daily at midnight
	// 	// rotatelogs.WithRotationCount(uint(config.MaxBackups)), // retain file count
	// )
	// if err != nil {
	// 	return err
	// }

	// use lumberjack instead of rotatelogs
	fileRotator := &lumberjack.Logger{
		Filename:   filepath.Join(config.FileDir, config.AppName+".log"),
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}

	// Parse log level
	level := zap.NewAtomicLevel()
	err = level.UnmarshalText([]byte(config.Level))
	if err != nil {
		return nil, err
	}

	// Create cores
	var cores []zapcore.Core

	// File core - use custom formatter
	fileCore := zapcore.NewCore(
		NewFormatterEncoder(),
		zapcore.AddSync(fileRotator),
		level,
	)
	cores = append(cores, fileCore)

	// Console core (if enabled)
	if config.EnableConsole {
		consoleEncoderConfig := zap.NewDevelopmentEncoderConfig()
		consoleEncoderConfig.TimeKey = "time"
		consoleEncoderConfig.LevelKey = "level"
		consoleEncoderConfig.NameKey = "logger"
		consoleEncoderConfig.CallerKey = "caller"
		consoleEncoderConfig.MessageKey = "msg"
		consoleEncoderConfig.StacktraceKey = "stacktrace"
		consoleEncoderConfig.LineEnding = zapcore.DefaultLineEnding
		consoleEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		consoleEncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		consoleEncoderConfig.EncodeDuration = zapcore.StringDurationEncoder
		consoleEncoderConfig.EncodeCaller = projectRootCallerEncoder
		var consoleCore zapcore.Core
		if config.ConsoleEncoderConfig == "development" {
			consoleCore = zapcore.NewCore(
				zapcore.NewConsoleEncoder(consoleEncoderConfig),
				zapcore.AddSync(os.Stdout),
				level,
			)
		} else {
			consoleCore = zapcore.NewCore(
				NewFormatterEncoder(),
				zapcore.AddSync(os.Stdout),
				level,
			)
		}
		cores = append(cores, consoleCore)
	}

	// Create logger with caller skip
	core := zapcore.NewTee(cores...)
	zapLogger := zap.New(core,
		zap.AddCaller(),
		// zap.AddCallerSkip(config.CallerSkip), // caller skip
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	// Create sugared logger
	log = &Logger{
		SugaredLogger: zapLogger.Sugar(),
	}

	return log, nil
}

// Debug logs a message at debug level
func Debug(args ...interface{}) {
	DefaultLogger.Debug(args...)
}

// Debugf logs a formatted message at debug level
func Debugf(format string, args ...interface{}) {
	DefaultLogger.Debugf(format, args...)
}

// Info logs a message at info level
func Info(args ...interface{}) {
	DefaultLogger.Info(args...)
}

// Infof logs a formatted message at info level
func Infof(format string, args ...interface{}) {
	DefaultLogger.Infof(format, args...)
}

// Warn logs a message at warn level
func Warn(args ...interface{}) {
	DefaultLogger.Warn(args...)
}

// Warnf logs a formatted message at warn level
func Warnf(format string, args ...interface{}) {
	DefaultLogger.Warnf(format, args...)
}

// Error logs a message at error level
func Error(args ...interface{}) {
	DefaultLogger.Error(args...)
}

// Errorf logs a formatted message at error level
func Errorf(format string, args ...interface{}) {
	DefaultLogger.Errorf(format, args...)
}

// Fatal logs a message at fatal level and then calls os.Exit(1)
func Fatal(args ...interface{}) {
	DefaultLogger.Fatal(args...)
}

// Fatalf logs a formatted message at fatal level and then calls os.Exit(1)
func Fatalf(format string, args ...interface{}) {
	DefaultLogger.Fatalf(format, args...)
}

// WithFields adds structured fields to the logging context
func WithFields(fields map[string]interface{}) *Logger {
	return &Logger{DefaultLogger.With(fields)}
}

// Sync flushes any buffered log entries
func Sync() error {
	return DefaultLogger.Sync()
}
