package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"
)

func newInventoryClient() *http.Client {
	return &http.Client{
		// Fresh HTTP/1 connections prevent transparent GET retries after disconnects.
		Transport: &http.Transport{DisableKeepAlives: true},
		Timeout:   5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func inventoryError(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		http.Error(w, "Inventory timed out", http.StatusGatewayTimeout)
		return
	}
	http.Error(w, "Inventory request failed", http.StatusBadGateway)
}

func handleCatalogue(client *http.Client, inventoryBaseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, inventoryBaseURL+"/inventory", nil)
		if err != nil {
			http.Error(w, "Invalid Inventory request", http.StatusInternalServerError)
			return
		}

		resp, err := client.Do(req)
		if err != nil {
			inventoryError(w, r, err)
			return
		}
		defer resp.Body.Close()

		if r.Context().Err() != nil {
			return
		}
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Unexpected Inventory status", http.StatusBadGateway)
			return
		}

		// Read the small response in full before committing HTTP 200.
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			inventoryError(w, r, err)
			return
		}
		if r.Context().Err() != nil {
			return
		}
		w.Write(body)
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
