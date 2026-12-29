package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestHandleCatalogue(t *testing.T) {
	const want = "inventory fixture\n"
	var calls atomic.Int32
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/inventory" {
			t.Errorf("received %s %s, want GET /inventory", r.Method, r.URL.RequestURI())
		}
		io.WriteString(w, want)
	}))
	defer inventory.Close()

	handler := handleCatalogue(newInventoryClient(), inventory.URL)
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, "/catalogue", nil))

	if got := calls.Load(); got != 1 {
		t.Errorf("Inventory calls = %d, want 1", got)
	}
	if rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("response = %d %q, want 200 %q", rec.Code, rec.Body.String(), want)
	}
}

func TestCatalogueRejectsInvalidResponses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		serve http.HandlerFunc
	}{
		{"unavailable", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}},
		{"no content", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}},
		{"redirect", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/inventory" {
				t.Error("Catalogue followed an Inventory redirect")
				return
			}
			http.Redirect(w, r, "/other", http.StatusFound)
		}},
		{"incomplete body", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "100")
			io.WriteString(w, "partial")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inventory := httptest.NewServer(tc.serve)
			defer inventory.Close()

			handler := handleCatalogue(newInventoryClient(), inventory.URL)
			rec := httptest.NewRecorder()
			handler(rec, httptest.NewRequest(http.MethodGet, "/catalogue", nil))
			if rec.Code != http.StatusBadGateway {
				t.Errorf("status = %d, want 502", rec.Code)
			}
		})
	}
}

func TestHealthBypassesCatalogue(t *testing.T) {
	calls := 0
	mux := newMux(func(w http.ResponseWriter, r *http.Request) {
		calls++
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "OK\n" {
		t.Errorf("health response = %d %q", rec.Code, rec.Body.String())
	}
	if calls != 0 {
		t.Fatalf("health probe invoked Catalogue %d times", calls)
	}

	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/catalogue", nil))
	if calls != 1 {
		t.Errorf("work handler calls = %d, want 1", calls)
	}
}
