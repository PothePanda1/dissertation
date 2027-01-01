package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestOutcomes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/gateway":
			w.WriteHeader(http.StatusGatewayTimeout)
		case "/partial":
			w.Header().Set("Content-Length", "10")
			w.Write([]byte("short"))
		default:
			w.Write([]byte("OK"))
		}
	}))
	defer server.Close()
	client := newCatalogueClient()
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer stop()

	for _, tc := range []struct {
		ctx     context.Context
		url     string
		status  int
		outcome string
	}{
		{t.Context(), server.URL + "/gateway", 504, "http_error"},
		{t.Context(), server.URL + "/partial", 200, "read_error"},
		{cancelled, server.URL, 0, "cancelled"},
		{expired, server.URL, 0, "timeout"},
		{t.Context(), "://", 0, "request_error"},
		{t.Context(), server.URL, 200, "success"},
	} {
		got := sendRequest(tc.ctx, client, tc.url)
		if got.status != tc.status || got.outcome != tc.outcome || got.started.IsZero() || got.duration < 0 {
			t.Errorf("want %d %s, got %+v", tc.status, tc.outcome, got)
		}
	}
	server.Close()
	if got := sendRequest(t.Context(), client, server.URL); got.outcome != "transport_error" || got.status != 0 {
		t.Errorf("closed server: %+v", got)
	}
}
