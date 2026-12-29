package main

import (
	"io"
	"log"
	"net/http"
	"time"
)

func newInventoryClient() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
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
			http.Error(w, "Inventory request failed", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Unexpected Inventory status", http.StatusBadGateway)
			return
		}

		// Read the small response in full before committing HTTP 200.
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Incomplete Inventory response", http.StatusBadGateway)
			return
		}
		w.Write(body)
	}
}

func main() {
	client := newInventoryClient()
	http.HandleFunc("GET /catalogue", handleCatalogue(client, "http://localhost:8081"))

	log.Println("Catalogue running at http://localhost:8080/catalogue")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
