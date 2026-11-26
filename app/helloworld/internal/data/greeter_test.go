package data

import (
	"context"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/atreus/log"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

func TestGreeterRepoCRUDAndConcurrency(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	d, cleanup, err := NewData(nil, logger)
	if err != nil {
		t.Fatalf("NewData error: %v", err)
	}
	defer cleanup()

	repo := NewGreeterRepo(d, logger)
	ctx := context.Background()

	// Storage miss must return typed domain NotFound, never fabricate domain defaults.
	if _, err := repo.FindByName(ctx, "missing"); !v1.IsGreetingNotFound(err) {
		t.Fatalf("expected GreetingNotFound on storage miss, got %v", err)
	}

	// Concurrent writes must be race-free.
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			name := fmt.Sprintf("user-%02d", idx)
			if _, err := repo.Create(ctx, &biz.Greeting{Name: name, Content: "hi " + name}); err != nil {
				t.Errorf("concurrent Create(%s) failed: %v", name, err)
			}
		}(i)
	}
	wg.Wait()

	// Deterministic pagination check.
	page1, total, err := repo.List(ctx, biz.ListOffset(0), biz.ListLimit(5))
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if total != workers || len(page1) != 5 {
		t.Fatalf("expected total=%d len=5, got total=%d len=%d", workers, total, len(page1))
	}

	// Defensive copy check: mutating returned DO must not mutate internal PO state.
	page1[0].Content = "corrupted"
	reloaded, err := repo.FindByName(ctx, page1[0].Name)
	if err != nil {
		t.Fatalf("FindByName failed: %v", err)
	}
	if reloaded.Content == "corrupted" {
		t.Fatal("data layer leaked internal PO pointer to caller")
	}
}
