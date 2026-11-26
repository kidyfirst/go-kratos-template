package log

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func TestJSONLoggerAndTraceInjection(t *testing.T) {
	var buf bytes.Buffer
	logger := New(
		WithOutput(&buf),
		WithFormat(FormatJSON),
		WithLevel("info"),
		WithService("node-01", "helloworld", "v1.0.0"),
	)

	// Debug must be filtered out when level is info.
	NewHelper(logger).Debug("should-not-appear")
	if buf.Len() != 0 {
		t.Fatalf("expected debug message to be filtered, got %s", buf.String())
	}

	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	ContextLogger(ctx, logger).Infow("msg", "hello structured", "user", "alice")

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("invalid json log %q: %v", buf.String(), err)
	}
	if entry["level"] != "INFO" {
		t.Errorf("expected INFO level, got %v", entry["level"])
	}
	if entry["service.name"] != "helloworld" {
		t.Errorf("expected service.name=helloworld, got %v", entry["service.name"])
	}
	if entry["trace.id"] != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Errorf("expected trace.id injected, got %v", entry["trace.id"])
	}
	if !strings.Contains(buf.String(), "hello structured") {
		t.Errorf("expected message in output, got %s", buf.String())
	}
}
