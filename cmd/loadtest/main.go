package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Keep the result of one request together: where it started, how long it took,
// which HTTP status arrived, and which kind of outcome occurred.
type requestResult struct {
	started  time.Time
	duration time.Duration
	status   int
	outcome  string
}

// sendRequest measures through the final body read or the first failure.
func sendRequest(ctx context.Context, client *http.Client, url string) (result requestResult) {
	result.started = time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.duration = time.Since(result.started)
		result.outcome = "request_error"
		return
	}

	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		result.status = resp.StatusCode
		// io.Copy reads the complete response body. Success is only recorded once
		// the whole body has arrived, rather than merely when the headers arrive.
		_, err = io.Copy(io.Discard, resp.Body)
	}
	result.duration = time.Since(result.started)
	switch {
	case errors.Is(err, context.Canceled):
		result.outcome = "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		result.outcome = "timeout"
	case err != nil && result.status != 0:
		result.outcome = "read_error"
	case err != nil:
		result.outcome = "transport_error"
	case result.status != http.StatusOK:
		result.outcome = "http_error"
	default:
		result.outcome = "success"
	}
	return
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
	// These are ten sequential attempts, not a generated concurrent workload yet.
	for i := 1; i <= 10; i++ {
		result := sendRequest(context.Background(), client, "http://localhost:8080/catalogue")
		fmt.Printf("request=%d start_unix_ns=%d latency_ns=%d status=%d outcome=%s\n",
			i, result.started.UnixNano(), result.duration.Nanoseconds(), result.status, result.outcome)
	}
}
