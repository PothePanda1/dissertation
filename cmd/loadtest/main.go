package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// sendRequest measures latency through the final response byte.
func sendRequest(client *http.Client, number int) error {
	start := time.Now()

	response, err := client.Get("http://localhost:8080/catalogue")
	if err != nil {
		return err
	}
	defer response.Body.Close()

	// Reading to EOF allows connection reuse.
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
	// The timeout includes reading the response body.
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for i := 1; i <= 10; i++ {
		if err := sendRequest(client, i); err != nil {
			log.Fatalf("Request %d failed: %v", i, err)
		}
	}
}
