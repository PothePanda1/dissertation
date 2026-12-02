package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"time"
)

// doWork produces a repeatable, CPU-bound workload
func doWork(iterations int) [32]byte {
	result := sha256.Sum256([]byte("synthetic workload"))

	for i := 0; i < iterations; i++ {
		result = sha256.Sum256(result[:])
	}

	return result
}

func handleWork(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Keep processing work per request fixed, so load tests only vary incoming traffic
	result := doWork(100_000)

	fmt.Fprintf(w, "Work completed\nResult: %x\n", result)

	duration := time.Since(start)

	// Printing a log for every request adds overhead and may slow the server under heavy traffic
	log.Printf("Handled %s in %s", r.URL.Path, duration)
}

func main() {
	http.HandleFunc("/work", handleWork)

	log.Println("Server running at http://localhost:8080/work")

	// No concurrency limit implemented yet
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
