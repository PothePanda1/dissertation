package main

import (
	"bytes"
	"context"
	"log"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Hold work at its first cancellation check to make overlap deterministic.
type pausedWork struct {
	context.Context
	once    sync.Once
	entered chan<- struct{}
	release <-chan struct{}
}

func (p *pausedWork) Err() error {
	p.once.Do(func() {
		p.entered <- struct{}{}
		<-p.release
	})
	return p.Context.Err()
}

func TestInventoryMeasurements(t *testing.T) {
	var records bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&records)
	mux := newMux(handleInventory)
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var group sync.WaitGroup
	for _, parent := range []context.Context{ctx, t.Context()} {
		work := &pausedWork{Context: parent, entered: entered, release: release}
		group.Go(func() {
			mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(work, "GET", "/inventory", nil))
		})
	}
	for range 2 {
		select {
		case <-entered:
		case <-time.After(3 * time.Second):
			close(release)
			group.Wait()
			t.Fatal("work did not overlap")
		}
	}
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health", nil))
	if got := activeWork.Load(); got != 2 {
		t.Errorf("active work = %d, want 2", got)
	}
	cancel()
	close(release)
	group.Wait()
	if got := activeWork.Load(); got != 0 {
		t.Errorf("active work after completion = %d", got)
	}
	text := records.String()
	if strings.Count(text, "outcome=") != 2 || !strings.Contains(text, "outcome=cancelled") ||
		!strings.Contains(text, "outcome=success") || !strings.Contains(text, "active_entry=2 ") {
		t.Errorf("unexpected measurements:\n%s", text)
	}
}
