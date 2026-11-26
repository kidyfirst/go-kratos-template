package grpc

import (
	"io"
	"testing"
	"time"

	"github.com/atreus-go/atreus/log"
)

func TestNewGRPCServerConstructsCleanly(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	srv := NewServer(
		WithAddress("127.0.0.1:0"),
		WithTimeout(2*time.Second),
		WithLogger(logger),
	)
	if srv == nil {
		t.Fatal("expected non-nil gRPC server")
	}
}
