package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestInventoryTimeout(t *testing.T) {
	for _, phase := range []string{"headers", "body"} {
		t.Run(phase, func(t *testing.T) {
			stalled := make(chan struct{})
			release := make(chan struct{})
			inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if phase == "body" {
					io.WriteString(w, "partial")
					w.(http.Flusher).Flush()
				}
				close(stalled)
				select {
				case <-r.Context().Done():
				case <-release:
				}
			}))
			defer inventory.Close()
			defer close(release)

			client := newInventoryClient()
			client.Timeout = 500 * time.Millisecond
			rec := httptest.NewRecorder()
			handleCatalogue(client, inventory.URL)(rec, httptest.NewRequest("GET", "/catalogue", nil))
			select {
			case <-stalled:
			default:
				t.Fatal("timeout occurred before the intended stall")
			}
			if rec.Code != http.StatusGatewayTimeout {
				t.Errorf("status = %d, want 504", rec.Code)
			}
		})
	}
}

func TestCallerCancellationReachesInventory(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	release := make(chan struct{})
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(cancelled)
		case <-release:
		}
	}))
	defer inventory.Close()

	client := newInventoryClient()
	// Keep the downstream timeout outside the cancellation assertion window.
	client.Timeout = 30 * time.Second
	catalogue := httptest.NewServer(handleCatalogue(client, inventory.URL))
	defer catalogue.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, catalogue.URL+"/catalogue", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		resp, err := catalogue.Client().Do(req)
		if err == nil {
			resp.Body.Close()
		}
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("Inventory never received the request")
	}
	cancel()
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Fatal("Inventory did not observe caller cancellation")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("caller error = %v, want context.Canceled", err)
	}
}

func TestInventoryConnectionRecovery(t *testing.T) {
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "recovered")
	}))
	defer inventory.Close()

	client := newInventoryClient()
	var attempts atomic.Int32
	client.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if attempts.Add(1) == 1 {
			return nil, errors.New("simulated connection failure")
		}
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	handler := handleCatalogue(client, inventory.URL)
	for _, want := range []int{http.StatusBadGateway, http.StatusOK} {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest("GET", "/catalogue", nil))
		if rec.Code != want {
			t.Fatalf("status = %d, want %d", rec.Code, want)
		}
	}
}

func TestNoReplayAfterDisconnect(t *testing.T) {
	var calls atomic.Int32
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 2 {
			panic(http.ErrAbortHandler)
		}
		io.WriteString(w, "ok")
	}))
	defer inventory.Close()

	handler := handleCatalogue(newInventoryClient(), inventory.URL)
	for _, want := range []int{http.StatusOK, http.StatusBadGateway} {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest("GET", "/catalogue", nil))
		if rec.Code != want {
			t.Errorf("status = %d, want %d", rec.Code, want)
		}
	}
	if got := calls.Load(); got != 2 {
		t.Errorf("Inventory calls = %d, want 2", got)
	}
}
