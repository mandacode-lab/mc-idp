package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mandacode-lab/mc-idp/internal/port/logger"
)

// mockLogger captures log events for testing
type mockLogger struct {
	debugEvents []mockLogEvent
	infoEvents  []mockLogEvent
	warnEvents  []mockLogEvent
	errorEvents []mockLogEvent
}

type mockLogEvent struct {
	msg    string
	fields map[string]any
}

func newMockLogger() *mockLogger {
	return &mockLogger{
		debugEvents: make([]mockLogEvent, 0),
		infoEvents:  make([]mockLogEvent, 0),
		warnEvents:  make([]mockLogEvent, 0),
		errorEvents: make([]mockLogEvent, 0),
	}
}

func (m *mockLogger) Debug() logger.LogEvent {
	return &mockLogEventBuilder{
		logger: m,
		level:  "debug",
		fields: make(map[string]any),
	}
}

func (m *mockLogger) Info() logger.LogEvent {
	return &mockLogEventBuilder{
		logger: m,
		level:  "info",
		fields: make(map[string]any),
	}
}

func (m *mockLogger) Warn() logger.LogEvent {
	return &mockLogEventBuilder{
		logger: m,
		level:  "warn",
		fields: make(map[string]any),
	}
}

func (m *mockLogger) Error() logger.LogEvent {
	return &mockLogEventBuilder{
		logger: m,
		level:  "error",
		fields: make(map[string]any),
	}
}

func (m *mockLogger) WithContext(_ context.Context) logger.Logger {
	return m
}

func (m *mockLogger) WithFields(_ ...logger.Field) logger.Logger {
	return m
}

func (m *mockLogger) addEvent(level string, msg string, fields map[string]any) {
	event := mockLogEvent{
		msg:    msg,
		fields: fields,
	}

	switch level {
	case "debug":
		m.debugEvents = append(m.debugEvents, event)
	case "info":
		m.infoEvents = append(m.infoEvents, event)
	case "warn":
		m.warnEvents = append(m.warnEvents, event)
	case "error":
		m.errorEvents = append(m.errorEvents, event)
	}
}

// mockLogEventBuilder builds log events
type mockLogEventBuilder struct {
	logger *mockLogger
	level  string
	fields map[string]any
}

func (b *mockLogEventBuilder) Str(key string, value string) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Strs(key string, value []string) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Int(key string, value int) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Int64(key string, value int64) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Float64(key string, value float64) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Bool(key string, value bool) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Err(err error) logger.LogEvent {
	if err != nil {
		b.fields["error"] = err
	}
	return b
}

func (b *mockLogEventBuilder) Any(key string, value any) logger.LogEvent {
	b.fields[key] = value
	return b
}

func (b *mockLogEventBuilder) Fields(fields ...logger.Field) logger.LogEvent {
	for _, f := range fields {
		b.fields[f.Key] = f.Value
	}
	return b
}

func (b *mockLogEventBuilder) Msg(msg string) {
	b.logger.addEvent(b.level, msg, b.fields)
}

func (b *mockLogEventBuilder) Send() {
	b.logger.addEvent(b.level, "", b.fields)
}

func TestLoggingMiddleware_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test?foo=bar", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, mockLog.infoEvents, 1)

	event := mockLog.infoEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, "GET", event.fields["method"])
	assert.Equal(t, "/test", event.fields["path"])
	assert.Equal(t, "foo=bar", event.fields["query"])
	assert.Equal(t, 200, event.fields["status"])
	assert.NotNil(t, event.fields["latency_ms"])
	assert.Len(t, mockLog.errorEvents, 0)
	assert.Len(t, mockLog.warnEvents, 0)
}

func TestLoggingMiddleware_ClientError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)

	// Should log at warn level for 4xx
	require.Len(t, mockLog.warnEvents, 1)
	assert.Len(t, mockLog.errorEvents, 0)
	assert.Len(t, mockLog.infoEvents, 0)

	event := mockLog.warnEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, 404, event.fields["status"])
}

func TestLoggingMiddleware_ServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)

	// Should log at error level for 5xx
	require.Len(t, mockLog.errorEvents, 1)
	assert.Len(t, mockLog.warnEvents, 0)
	assert.Len(t, mockLog.infoEvents, 0)

	event := mockLog.errorEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, 500, event.fields["status"])
}

func TestLoggingMiddleware_WithError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		testErr := errors.New("test error")
		_ = c.Error(testErr)
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)

	// Should log at warn level (404), not error level (hasErrors)
	require.Len(t, mockLog.warnEvents, 1)
	assert.Len(t, mockLog.errorEvents, 0)

	event := mockLog.warnEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, 404, event.fields["status"])

	// Should include error details
	errs, ok := event.fields["errors"].([]string)
	require.True(t, ok)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0], "test error")
	assert.NotNil(t, event.fields["error"])
}

func TestLoggingMiddleware_WithError500(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		testErr := errors.New("database error")
		_ = c.Error(testErr)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)

	// Should log at error level (500)
	require.Len(t, mockLog.errorEvents, 1)
	assert.Len(t, mockLog.warnEvents, 0)

	event := mockLog.errorEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, 500, event.fields["status"])

	// Should include error details
	errs, ok := event.fields["errors"].([]string)
	require.True(t, ok)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0], "database error")
	assert.NotNil(t, event.fields["error"])
}

func TestLoggingMiddleware_ErrorWith200Status(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		testErr := errors.New("something went wrong")
		_ = c.Error(testErr)
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	// Should log at error level (hasErrors with 2xx status is abnormal)
	require.Len(t, mockLog.errorEvents, 1)
	assert.Len(t, mockLog.warnEvents, 0)
	assert.Len(t, mockLog.infoEvents, 0)

	event := mockLog.errorEvents[0]
	assert.Equal(t, "HTTP request", event.msg)
	assert.Equal(t, 200, event.fields["status"])

	// Should include error_count
	assert.Equal(t, 1, event.fields["error_count"])

	// Should include error details
	errors, ok := event.fields["errors"].([]string)
	require.True(t, ok)
	assert.Len(t, errors, 1)
	assert.Contains(t, errors[0], "something went wrong")
	assert.NotNil(t, event.fields["error"])
}

func TestLoggingMiddleware_MultipleErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockLog := newMockLogger()
	router := gin.New()
	router.Use(LoggingMiddleware(mockLog))
	router.GET("/test", func(c *gin.Context) {
		_ = c.Error(errors.New("error 1"))
		_ = c.Error(errors.New("error 2"))
		_ = c.Error(errors.New("error 3"))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)

	require.Len(t, mockLog.errorEvents, 1)
	event := mockLog.errorEvents[0]

	// Should include all error messages
	errors, ok := event.fields["errors"].([]string)
	require.True(t, ok)
	assert.Len(t, errors, 3)
	assert.Contains(t, errors[0], "error 1")
	assert.Contains(t, errors[1], "error 2")
	assert.Contains(t, errors[2], "error 3")
}
