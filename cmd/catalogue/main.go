package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

func newInventoryClient() *http.Client {
	return &http.Client{
		// Use a fresh connection for every call. This prevents Go from automatically
		// repeating a GET if a connection breaks, which could send duplicate work.
		Transport: &http.Transport{DisableKeepAlives: true},
		Timeout:   5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

var outstanding atomic.Int64

type catalogueMeasurement struct {
	downstream      time.Duration
	inventoryStatus int
	outcome         string
}

func (m *catalogueMeasurement) inventoryError(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		m.outcome = "cancelled"
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		m.outcome = "timeout"
		http.Error(w, "Inventory timed out", http.StatusGatewayTimeout)
		return
	}
	if m.inventoryStatus == 0 {
		m.outcome = "transport_error"
	} else {
		m.outcome = "read_error"
	}
	http.Error(w, "Inventory request failed", http.StatusBadGateway)
}

func handleCatalogue(client *http.Client, inventoryBaseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		atEntry := outstanding.Add(1)
		// -1 means client.Do was never called.
		m := catalogueMeasurement{downstream: -1}
		defer func() {
			// This runs for every exit path, including errors and early returns.
			duration := time.Since(start)
			remaining := outstanding.Add(-1)
			log.Printf("service=catalogue start_unix_ns=%d handler_ns=%d downstream_ns=%d inventory_status=%d outstanding_entry=%d outstanding_exit=%d outcome=%s",
				start.UnixNano(), duration.Nanoseconds(), m.downstream.Nanoseconds(), m.inventoryStatus, atEntry, remaining, m.outcome)
		}()

		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, inventoryBaseURL+"/inventory", nil)
		if err != nil {
			m.outcome = "request_error"
			http.Error(w, "Invalid Inventory request", http.StatusInternalServerError)
			return
		}

		downstreamStart := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			m.downstream = time.Since(downstreamStart)
			m.inventoryError(w, r, err)
			return
		}
		defer resp.Body.Close()
		m.inventoryStatus = resp.StatusCode

		// Non-200 calls end at headers. Only successful bodies are used.
		var body []byte
		if resp.StatusCode == http.StatusOK {
			body, err = io.ReadAll(resp.Body)
		}
		m.downstream = time.Since(downstreamStart)
		switch {
		case r.Context().Err() != nil:
			m.outcome = "cancelled"
		case err != nil:
			m.inventoryError(w, r, err)
		case resp.StatusCode != http.StatusOK:
			m.outcome = "http_error"
			http.Error(w, "Unexpected Inventory status", http.StatusBadGateway)
		default:
			m.outcome = "success"
			if _, err := w.Write(body); err != nil {
				m.outcome = "write_error"
			}
		}
	}
}

func newMux(work http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalogue", work)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "OK\n")
	})
	return mux
}

func main() {
	client := newInventoryClient()
	mux := newMux(handleCatalogue(client, "http://localhost:8081"))

	log.Println("Catalogue running at http://localhost:8080/catalogue")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
