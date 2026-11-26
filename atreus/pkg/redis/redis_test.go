package redis

import (
	"errors"
	"testing"
)

func TestNewClientValidation(t *testing.T) {
	if _, _, err := NewClient(nil); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for nil config, got %v", err)
	}
	if _, _, err := NewClient(&Config{Addr: ""}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for empty addr, got %v", err)
	}

	rdb, cleanup, err := NewClient(&Config{Addr: "127.0.0.1:6379", PingOnStart: false})
	if err != nil || rdb == nil {
		t.Fatalf("expected lazy client creation to succeed, got err=%v", err)
	}
	cleanup()
}
