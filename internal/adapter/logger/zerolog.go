package logger

import (
	"context"
	"io"
	"os"

	"github.com/mandacode-com/mandacode-idp/internal/port/logger"
	"github.com/rs/zerolog"
)

// ZerologLogger implements logger.Logger using zerolog.
type ZerologLogger struct {
	log zerolog.Logger
}

// NewZerologLogger creates a new zerolog-based logger.
func NewZerologLogger(opts ...Option) *ZerologLogger {
	cfg := &config{
		output: os.Stdout,
		level:  zerolog.InfoLevel,
		pretty: false,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	var output io.Writer = cfg.output
	if cfg.pretty {
		output = zerolog.ConsoleWriter{Out: cfg.output}
	}

	log := zerolog.New(output).
		Level(cfg.level).
		With().
		Timestamp().
		Logger()

	return &ZerologLogger{log: log}
}

var _ logger.Logger = (*ZerologLogger)(nil)

func (l *ZerologLogger) Debug(msg string, fields ...logger.Field) {
	l.logWithFields(l.log.Debug(), fields).Msg(msg)
}

func (l *ZerologLogger) Info(msg string, fields ...logger.Field) {
	l.logWithFields(l.log.Info(), fields).Msg(msg)
}

func (l *ZerologLogger) Warn(msg string, fields ...logger.Field) {
	l.logWithFields(l.log.Warn(), fields).Msg(msg)
}

func (l *ZerologLogger) Error(msg string, fields ...logger.Field) {
	l.logWithFields(l.log.Error(), fields).Msg(msg)
}

func (l *ZerologLogger) WithContext(ctx context.Context) logger.Logger {
	// Extract context values (e.g., request ID, trace ID)
	newLog := l.log.With().Logger()

	if requestID, ok := ctx.Value("request_id").(string); ok {
		newLog = newLog.With().Str("request_id", requestID).Logger()
	}
	if traceID, ok := ctx.Value("trace_id").(string); ok {
		newLog = newLog.With().Str("trace_id", traceID).Logger()
	}

	return &ZerologLogger{log: newLog}
}

func (l *ZerologLogger) WithFields(fields ...logger.Field) logger.Logger {
	ctx := l.log.With()
	for _, f := range fields {
		ctx = l.addField(ctx, f)
	}
	return &ZerologLogger{log: ctx.Logger()}
}

func (l *ZerologLogger) logWithFields(event *zerolog.Event, fields []logger.Field) *zerolog.Event {
	for _, f := range fields {
		event = l.addFieldToEvent(event, f)
	}
	return event
}

func (l *ZerologLogger) addField(ctx zerolog.Context, f logger.Field) zerolog.Context {
	switch v := f.Value.(type) {
	case string:
		return ctx.Str(f.Key, v)
	case int:
		return ctx.Int(f.Key, v)
	case int64:
		return ctx.Int64(f.Key, v)
	case float64:
		return ctx.Float64(f.Key, v)
	case bool:
		return ctx.Bool(f.Key, v)
	case error:
		return ctx.Err(v)
	default:
		return ctx.Interface(f.Key, v)
	}
}

func (l *ZerologLogger) addFieldToEvent(event *zerolog.Event, f logger.Field) *zerolog.Event {
	switch v := f.Value.(type) {
	case string:
		return event.Str(f.Key, v)
	case int:
		return event.Int(f.Key, v)
	case int64:
		return event.Int64(f.Key, v)
	case float64:
		return event.Float64(f.Key, v)
	case bool:
		return event.Bool(f.Key, v)
	case error:
		return event.Err(v)
	default:
		return event.Interface(f.Key, v)
	}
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
		l, err := zerolog.ParseLevel(level)
		if err != nil {
			l = zerolog.InfoLevel
		}
		c.level = l
	}
}

func WithPretty(pretty bool) Option {
	return func(c *config) {
		c.pretty = pretty
	}
}
