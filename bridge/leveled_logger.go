package bridge

import "strings"

// LogLevel represents the severity level of a log message
type LogLevel int

const (
	// LevelDebug logs everything
	LevelDebug LogLevel = iota
	// LevelInfo logs info, error and above
	LevelInfo
	// LevelError logs only errors
	LevelError
)

// ParseLogLevel converts a string to a LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// LeveledLogger wraps a logger and filters messages by level
type LeveledLogger struct {
	inner logger
	level LogLevel
}

// NewLeveledLogger creates a new LeveledLogger that filters messages below the specified level
func NewLeveledLogger(inner logger, level LogLevel) *LeveledLogger {
	return &LeveledLogger{
		inner: inner,
		level: level,
	}
}

// Debug logs a debug message (only if level is LevelDebug)
func (l *LeveledLogger) Debug(msg string, rec map[string]interface{}) {
	if l.level <= LevelDebug {
		l.inner.Debug(msg, rec)
	}
}

// Debugf logs a formatted debug message (only if level is LevelDebug)
func (l *LeveledLogger) Debugf(format string, args ...interface{}) {
	if l.level <= LevelDebug {
		l.inner.Debugf(format, args...)
	}
}

// Infof logs a formatted info message (only if level is LevelDebug or LevelInfo)
func (l *LeveledLogger) Infof(format string, args ...interface{}) {
	if l.level <= LevelInfo {
		l.inner.Infof(format, args...)
	}
}

// Error logs an error message (always logged)
func (l *LeveledLogger) Error(msg string, rec map[string]interface{}) {
	l.inner.Error(msg, rec)
}

// Errorf logs a formatted error message (always logged)
func (l *LeveledLogger) Errorf(format string, args ...interface{}) {
	l.inner.Errorf(format, args...)
}
