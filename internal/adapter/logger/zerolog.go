package logger

import (
	"context"
	"io"
	"os"

	"github.com/mandacode-lab/mc-idp/internal/port/logger"
	"github.com/rs/zerolog"
)

// zerologLogger implements logger.Logger using zerolog.
type zerologLogger struct {
	log zerolog.Logger
}

// zerologEvent implements logger.LogEvent using zerolog.Event.
type zerologEvent struct {
	event *zerolog.Event
}

// NewZerologLogger creates a new zerolog-based logger.
func NewZerologLogger(opts ...Option) logger.Logger {
	cfg := &config{
		output: os.Stdout,
		level:  zerolog.InfoLevel,
		pretty: false,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	output := cfg.output
	if cfg.pretty {
		output = zerolog.ConsoleWriter{Out: cfg.output}
	}

	log := zerolog.New(output).
		Level(cfg.level).
		With().
		Timestamp().
		Logger()

	return &zerologLogger{log: log}
}

// LogEvent methods

func (e *zerologEvent) Str(key string, value string) logger.LogEvent {
	e.event.Str(key, value)
	return e
}

func (e *zerologEvent) Strs(key string, value []string) logger.LogEvent {
	e.event.Strs(key, value)
	return e
}

func (e *zerologEvent) Int(key string, value int) logger.LogEvent {
	e.event.Int(key, value)
	return e
}

func (e *zerologEvent) Int64(key string, value int64) logger.LogEvent {
	e.event.Int64(key, value)
	return e
}

func (e *zerologEvent) Float64(key string, value float64) logger.LogEvent {
	e.event.Float64(key, value)
	return e
}

func (e *zerologEvent) Bool(key string, value bool) logger.LogEvent {
	e.event.Bool(key, value)
	return e
}

func (e *zerologEvent) Err(err error) logger.LogEvent {
	e.event.Err(err)
	return e
}

func (e *zerologEvent) Any(key string, value any) logger.LogEvent {
	e.event.Interface(key, value)
	return e
}

func (e *zerologEvent) Fields(fields ...logger.Field) logger.LogEvent {
	for _, f := range fields {
		switch v := f.Value.(type) {
		case string:
			e.event.Str(f.Key, v)
		case int:
			e.event.Int(f.Key, v)
		case int64:
			e.event.Int64(f.Key, v)
		case float64:
			e.event.Float64(f.Key, v)
		case bool:
			e.event.Bool(f.Key, v)
		case error:
			e.event.Err(v)
		default:
			e.event.Interface(f.Key, v)
		}
	}
	return e
}

func (e *zerologEvent) Msg(msg string) {
	e.event.Msg(msg)
}

func (e *zerologEvent) Send() {
	e.event.Send()
}

// Logger methods

func (l *zerologLogger) Debug() logger.LogEvent {
	return &zerologEvent{event: l.log.Debug()}
}

func (l *zerologLogger) Info() logger.LogEvent {
	return &zerologEvent{event: l.log.Info()}
}

func (l *zerologLogger) Warn() logger.LogEvent {
	return &zerologEvent{event: l.log.Warn()}
}

func (l *zerologLogger) Error() logger.LogEvent {
	return &zerologEvent{event: l.log.Error()}
}

func (l *zerologLogger) WithContext(ctx context.Context) logger.Logger {
	// Extract context values (e.g., request ID, trace ID)
	ctxBuilder := l.log.With()

	if requestID, ok := ctx.Value("request_id").(string); ok {
		ctxBuilder = ctxBuilder.Str("request_id", requestID)
	}
	if traceID, ok := ctx.Value("trace_id").(string); ok {
		ctxBuilder = ctxBuilder.Str("trace_id", traceID)
	}

	return &zerologLogger{log: ctxBuilder.Logger()}
}

// Options

type config struct {
	output io.Writer
	level  zerolog.Level
	pretty bool
}

type Option func(*config)

func WithOutput(w io.Writer) Option {
	return func(c *config) {
		c.output = w
	}
}

func WithLevel(level string) Option {
	return func(c *config) {
		lvl, err := zerolog.ParseLevel(level)
		if err != nil {
			lvl = zerolog.InfoLevel
		}
		c.level = lvl
	}
}

func WithPretty(pretty bool) Option {
	return func(c *config) {
		c.pretty = pretty
	}
}
