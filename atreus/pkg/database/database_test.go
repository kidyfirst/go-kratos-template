package database

import (
	"errors"
	"testing"
)

func TestNewGORMValidation(t *testing.T) {
	if _, _, err := NewGORM(nil); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for nil config, got %v", err)
	}
	if _, _, err := NewGORM(&Config{Source: "   "}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for blank DSN, got %v", err)
	}
}
