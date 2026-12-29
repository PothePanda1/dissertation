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

	// Include the full response body in the latency measurement.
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

func newCatalogueClient() *http.Client {
	// The timeout includes reading the response body.
	return &http.Client{
		// Prevent transparent retries from increasing offered traffic.
		Transport: &http.Transport{DisableKeepAlives: true},
		Timeout:   10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func main() {
	client := newCatalogueClient()
	for i := 1; i <= 10; i++ {
		if err := sendRequest(client, i); err != nil {
			log.Fatalf("Request %d failed: %v", i, err)
		}
	}
}
