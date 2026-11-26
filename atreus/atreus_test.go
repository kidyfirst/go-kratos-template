package atreus

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestAppLifecycleAndMetadata(t *testing.T) {
	var started, stopped atomic.Bool

	md := map[string]string{"region": "ap-east-1"}
	app := New(
		WithID("node-1"),
		WithName("atreus-test"),
		WithVersion("v1.2.3"),
		WithMetadata(md),
		WithStopTimeout(2*time.Second),
		WithAfterStart(func(ctx context.Context) error {
			started.Store(true)
			return nil
		}),
		WithAfterStop(func(ctx context.Context) error {
			stopped.Store(true)
			return nil
		}),
	)

	// Mutating caller map must not affect internal metadata.
	md["region"] = "mutated"
	if got := app.Metadata()["region"]; got != "ap-east-1" {
		t.Fatalf("expected defensive metadata clone 'ap-east-1', got %q", got)
	}
	if app.ID() != "node-1" || app.Name() != "atreus-test" || app.Version() != "v1.2.3" {
		t.Fatalf("unexpected app identity: id=%s name=%s version=%s", app.ID(), app.Name(), app.Version())
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Run()
	}()

	deadline := time.Now().Add(2 * time.Second)
	for !started.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !started.Load() {
		t.Fatal("app did not trigger AfterStart hook")
	}

	if err := app.Stop(); err != nil {
		t.Fatalf("Stop returned error: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !stopped.Load() {
		t.Fatal("app did not trigger AfterStop hook")
	}
}
