package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleInventory(t *testing.T) {
	// Captured from GET /work at 80390c6 before moving the handler.
	const want = "Work completed\nResult: 0a0b85d743a6b1dc095d12291dc15035ba52988b0245dc06d6f6856408031a20\n"

	req := httptest.NewRequest(http.MethodGet, "/inventory", nil)
	rec := httptest.NewRecorder()
	handleInventory(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}
