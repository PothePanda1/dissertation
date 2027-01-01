package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

// Do the simulated work in small batches so an interrupted request can stop
// before it finishes all 100,000 calculations.
const cancellationInterval = 1024

// doWork checks for cancellation between batches of chained hashes.
func doWork(ctx context.Context, iterations int) ([32]byte, error) {
	result := sha256.Sum256([]byte("synthetic workload"))

	for start := 0; start < iterations; start += cancellationInterval {
		// Check whether Catalogue or the caller has cancelled this request.
		if err := ctx.Err(); err != nil {
			return [32]byte{}, err
		}
		for range min(cancellationInterval, iterations-start) {
			result = sha256.Sum256(result[:])
		}
	}

	return result, ctx.Err()
}

var activeWork atomic.Int64

type inventoryMeasurement struct {
	started                 time.Time
	processing              time.Duration
	activeEntry, activeExit int64
}

// measureWork excludes response writing from processing time and active work.
func (m *inventoryMeasurement) measureWork(ctx context.Context) ([32]byte, error) {
	m.activeEntry = activeWork.Add(1)
	defer func() {
		m.processing = time.Since(m.started)
		m.activeExit = activeWork.Add(-1)
	}()
	m.started = time.Now()
	return doWork(ctx, 100_000)
}

func handleInventory(w http.ResponseWriter, r *http.Request) {
	var m inventoryMeasurement
	result, err := m.measureWork(r.Context())
	outcome := "success"
	if err != nil {
		outcome = "cancelled"
	} else if _, err := fmt.Fprintf(w, "Work completed\nResult: %x\n", result); err != nil {
		outcome = "write_error"
	}
	log.Printf("service=inventory start_unix_ns=%d processing_ns=%d active_entry=%d active_exit=%d outcome=%s",
		m.started.UnixNano(), m.processing.Nanoseconds(), m.activeEntry, m.activeExit, outcome)
}

func newMux(work http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/inventory", work)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	return mux
}

func main() {
	mux := newMux(handleInventory)

	log.Println("Server running at http://localhost:8081/inventory")

	err := http.ListenAndServe(":8081", mux)
	if err != nil {
		log.Fatal(err)
	}
}
