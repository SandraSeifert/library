package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Status = %d, erwartet %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("Body = %q", got)
	}
}

func TestBooks(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	rec := httptest.NewRecorder()

	booksHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d", rec.Code)
	}
	var got []Book
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("Antwort ist kein gültiges JSON: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("%d Bücher, erwartet 3", len(got))
	}
}
