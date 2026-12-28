package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"time"
)

// doWork simulates CPU load with chained SHA-256 hashes.
func doWork(iterations int) [32]byte {
	result := sha256.Sum256([]byte("synthetic workload"))

	for i := 0; i < iterations; i++ {
		result = sha256.Sum256(result[:])
	}

	return result
}

func handleInventory(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Keep computational work constant across requests.
	result := doWork(100_000)

	fmt.Fprintf(w, "Work completed\nResult: %x\n", result)

	duration := time.Since(start)

	// Exclude logging overhead from the measured duration.
	log.Printf("Handled %s in %s", r.URL.Path, duration)
}

func main() {
	http.HandleFunc("/inventory", handleInventory)

	log.Println("Server running at http://localhost:8081/inventory")

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		log.Fatal(err)
	}
}
