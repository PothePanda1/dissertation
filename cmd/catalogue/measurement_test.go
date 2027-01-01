package main

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCatalogueMeasurements(t *testing.T) {
	var records bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&records)

	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		w.Write([]byte("OK"))
	}))
	defer inventory.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()

	mux := newMux(handleCatalogue(newInventoryClient(), inventory.URL))
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/catalogue", nil))
		})
	}
	for range 2 {
		select {
		case <-entered:
		case <-time.After(3 * time.Second):
			unblock()
			group.Wait()
			t.Fatal("requests did not overlap")
		}
	}
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health", nil))
	if got := outstanding.Load(); got != 2 {
		t.Errorf("outstanding = %d, want 2", got)
	}
	unblock()
	group.Wait()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "GET", "/catalogue", nil))
	handleCatalogue(newInventoryClient(), "://")(httptest.NewRecorder(), httptest.NewRequest("GET", "/catalogue", nil))

	if got := outstanding.Load(); got != 0 {
		t.Errorf("outstanding after completion = %d", got)
	}
	text := records.String()
	if strings.Count(text, "outcome=") != 4 || strings.Count(text, "outcome=success") != 2 ||
		!strings.Contains(text, "outcome=cancelled") || !strings.Contains(text, "outcome=request_error") ||
		!strings.Contains(text, "downstream_ns=-1 ") || !strings.Contains(text, "outstanding_entry=2 ") {
		t.Errorf("unexpected measurements:\n%s", text)
	}
}
