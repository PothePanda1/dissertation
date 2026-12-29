package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleInventory(t *testing.T) {
	// Captured from GET /work at 80390c6 before moving the handler.
	const want = "Work completed\nResult: 0a0b85d743a6b1dc095d12291dc15035ba52988b0245dc06d6f6856408031a20\n"

	req := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	rec := httptest.NewRecorder()
	handleInventory(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

// Cancel at the second checkpoint without depending on processor speed.
type cancelAfterBatch struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (c *cancelAfterBatch) Err() error {
	c.checks++
	if c.checks == 2 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestWorkStopsBetweenBatches(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	work := &cancelAfterBatch{Context: ctx, cancel: cancel}
	result, err := doWork(work, 100_000)
	if err != context.Canceled || work.checks != 2 || result != [32]byte{} {
		t.Fatalf("expected no result after cancellation, got %x, error %v, checks %d", result, err, work.checks)
	}
}

func TestCancelledInventoryWritesNoBody(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rec := httptest.NewRecorder()
	handleInventory(rec, httptest.NewRequestWithContext(ctx, "GET", "/inventory", nil))
	if rec.Body.Len() != 0 {
		t.Errorf("cancelled request wrote %q", rec.Body.String())
	}
}

func TestHealthBypassesInventory(t *testing.T) {
	calls := 0
	mux := newMux(func(w http.ResponseWriter, r *http.Request) {
		calls++
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "OK\n" {
		t.Errorf("health response = %d %q", rec.Code, rec.Body.String())
	}
	if calls != 0 {
		t.Fatalf("health probe invoked Inventory %d times", calls)
	}

	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/inventory", nil))
	if calls != 1 {
		t.Errorf("work handler calls = %d, want 1", calls)
	}
}
