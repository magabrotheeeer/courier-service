package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck_NoContent(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodHead, "/healthcheck", nil)
	w := httptest.NewRecorder()

	healthCheck(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("status code: got=%d want=%d", w.Code, http.StatusNoContent)
	}
	if body := w.Body.Len(); body != 0 {
		t.Fatalf("expected empty body, got %q", w.Body.String())
	}
}

func TestPing_OK(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	ping(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status code: got=%d want=%d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: got=%q want=%q", ct, "application/json")
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp["message"] != "pong" {
		t.Fatalf(`message: got=%v want="pong"`, resp["message"])
	}
}
