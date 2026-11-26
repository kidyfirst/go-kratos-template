package data

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/atreus-go/app/helloworld/internal/biz"
	"github.com/atreus-go/atreus/log"
	v1 "github.com/atreus-go/idl/helloworld/v1"
)

func TestGreeterRepoCRUDConcurrencyAndContext(t *testing.T) {
	logger := log.New(log.WithOutput(io.Discard))
	d, cleanup, err := NewData(nil, logger)
	if err != nil {
		t.Fatalf("NewData error: %v", err)
	}
	defer cleanup()

	repo := NewGreeterRepo(d, logger)
	tx := NewTransaction(d)
	ctx := context.Background()

	// 1. Storage miss must return typed domain NotFound, never fabricate domain defaults.
	if _, err := repo.FindByName(ctx, "missing"); !v1.IsGreetingNotFound(err) {
		t.Fatalf("expected GreetingNotFound on storage miss, got %v", err)
	}

	// 2. Context cancellation must be honored immediately.
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := repo.Create(canceledCtx, &biz.Greeting{Name: "x", Content: "y"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Create, got %v", err)
	}
	if err := tx.InTx(canceledCtx, func(ctx context.Context) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on InTx, got %v", err)
	}

	// 3. Transaction execution & concurrent writes must be race-free.
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			name := fmt.Sprintf("user-%02d", idx)
			err := tx.InTx(ctx, func(txCtx context.Context) error {
				_, err := repo.Create(txCtx, &biz.Greeting{Name: name, Content: "hi " + name})
				return err
			})
			if err != nil {
				t.Errorf("concurrent InTx Create(%s) failed: %v", name, err)
			}
		}(i)
	}
	wg.Wait()

	// 4. Deterministic pagination check.
	page1, total, err := repo.List(ctx, biz.ListOffset(0), biz.ListLimit(5))
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if total != workers || len(page1) != 5 {
		t.Fatalf("expected total=%d len=5, got total=%d len=%d", workers, total, len(page1))
	}

	// 5. Defensive copy check: mutating returned DO must not mutate internal PO state.
	page1[0].Content = "corrupted"
	reloaded, err := repo.FindByName(ctx, page1[0].Name)
	if err != nil {
		t.Fatalf("FindByName failed: %v", err)
	}
	if reloaded.Content == "corrupted" {
		t.Fatal("data layer leaked internal PO pointer to caller")
	}
}
