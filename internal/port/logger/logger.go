package logger

import "context"

// Logger defines the interface for structured logging.
type Logger interface {
	// Debug starts a new debug log event
	Debug() LogEvent
	// Info starts a new info log event
	Info() LogEvent
	// Warn starts a new warn log event
	Warn() LogEvent
	// Error starts a new error log event
	Error() LogEvent

	// WithContext returns a logger with context (e.g., request ID, trace ID)
	WithContext(ctx context.Context) Logger
}

// LogEvent represents a log event that can be chained with fields and sent
type LogEvent interface {
	// Str adds a string field
	Str(key string, value string) LogEvent
	// Strs adds a string slice field
	Strs(key string, value []string) LogEvent
	// Int adds an int field
	Int(key string, value int) LogEvent
	// Int64 adds an int64 field
	Int64(key string, value int64) LogEvent
	// Float64 adds a float64 field
	Float64(key string, value float64) LogEvent
	// Bool adds a bool field
	Bool(key string, value bool) LogEvent
	// Err adds an error field
	Err(err error) LogEvent
	// Any adds a field with any type
	Any(key string, value any) LogEvent

	// Fields adds multiple fields at once
	Fields(fields ...Field) LogEvent

	// Msg sends the log event with a message
	Msg(msg string)
	// Send sends the log event without a message
	Send()
}

// Field represents a key-value pair for structured logging.
type Field struct {
	Key   string
	Value any
}

// Helper functions for creating fields

func Str(key, value string) Field {
	return Field{Key: key, Value: value}
}

func Strs(key string, value []string) Field {
	return Field{Key: key, Value: value}
}

func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

func Any(key string, value any) Field {
	return Field{Key: key, Value: value}
}
