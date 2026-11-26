package http

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/atreus-go/atreus/log"
)

func TestNewHTTPServerHealthzEndpoint(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	srv := NewServer(
		WithAddress("127.0.0.1:0"),
		WithTimeout(2*time.Second),
		WithLogger(logger),
	)

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /healthz, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"SERVING"`) {
		t.Fatalf("expected SERVING payload, got %q", rec.Body.String())
	}
}
