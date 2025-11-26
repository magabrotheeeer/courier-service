package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteData_JSONAndStatus(t *testing.T) {
	t.Parallel()

	type payload struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	w := httptest.NewRecorder()
	in := payload{ID: 42, Name: "Alice"}

	WriteData(w, http.StatusCreated, in)

	if w.Code != http.StatusCreated {
		t.Fatalf("status: got=%d want=%d", w.Code, http.StatusCreated)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: got=%q want %q", ct, "application/json")
	}
	var out payload
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v; body=%q", err, w.Body.String())
	}
	if out != in {
		t.Fatalf("body: got=%+v want=%+v", out, in)
	}
}

func TestWriteText_JSONMapAndStatus(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteText(w, http.StatusOK, "message", "pong")

	if w.Code != http.StatusOK {
		t.Fatalf("status: got=%d want=%d", w.Code, http.StatusOK)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: got=%q want %q", ct, "application/json")
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v; body=%q", err, w.Body.String())
	}
	val, ok := out["message"]
	if !ok {
		t.Fatalf(`key "message" missing: body=%v`, out)
	}
	if val != "pong" {
		t.Fatalf(`value: got=%v want="pong"`, val)
	}
}

func TestWriteText_ArbitraryValue(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteText(w, http.StatusAccepted, "ok", true)

	if w.Code != http.StatusAccepted {
		t.Fatalf("status: got=%d want=%d", w.Code, http.StatusAccepted)
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v; body=%q", err, w.Body.String())
	}
	if out["ok"] != true {
		t.Fatalf("body: got=%v want=true", out["ok"])
	}
}
