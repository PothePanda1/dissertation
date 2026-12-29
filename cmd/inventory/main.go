package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"time"
)

const cancellationInterval = 1024

// doWork checks for cancellation between batches of chained hashes.
func doWork(ctx context.Context, iterations int) ([32]byte, error) {
	result := sha256.Sum256([]byte("synthetic workload"))

	for start := 0; start < iterations; start += cancellationInterval {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, err
		}
		for range min(cancellationInterval, iterations-start) {
			result = sha256.Sum256(result[:])
		}
	}

	return result, ctx.Err()
}

func handleInventory(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Keep computational work constant across successful requests.
	result, err := doWork(r.Context(), 100_000)
	if err != nil {
		return
	}

	fmt.Fprintf(w, "Work completed\nResult: %x\n", result)

	duration := time.Since(start)

	// Exclude logging overhead from the measured duration.
	log.Printf("Handled %s in %s", r.URL.Path, duration)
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
