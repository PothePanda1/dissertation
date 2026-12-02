package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Measure from the caller's perspective, including sending the request
// and receiving the complete response.
func sendRequest(client *http.Client, number int) error {
	start := time.Now()

	response, err := client.Get("http://localhost:8080/work")
	if err != nil {
		return err
	}
	defer response.Body.Close()

	// Consume the response without printing it, keeping output focused on measurements.
	_, err = io.Copy(io.Discard, response.Body)
	if err != nil {
		return err
	}

	duration := time.Since(start)

	fmt.Printf(
		"Request %02d | Status: %d | Time: %s\n",
		number,
		response.StatusCode,
		duration,
	)

	return nil
}

func main() {
	// Reuse one client so requests can reuse connections.
	// Set a timeout so an unresponsive server cannot stall the test indefinitely.
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Establish a sequential baseline before testing simultaneous requests.
	for i := 1; i <= 10; i++ {
		if err := sendRequest(client, i); err != nil {
			log.Fatalf("Request %d failed: %v", i, err)
		}
	}
}
