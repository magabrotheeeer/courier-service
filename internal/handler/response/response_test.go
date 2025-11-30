package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var out payload
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), "body=%q", w.Body.String())
	assert.Equal(t, in, out)
}

func TestWriteText_JSONMapAndStatus(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteText(w, http.StatusOK, "message", "pong")

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), "body=%q", w.Body.String())
	require.Contains(t, out, "message")
	assert.Equal(t, "pong", out["message"])
}

func TestWriteText_ArbitraryValue(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	WriteText(w, http.StatusAccepted, "ok", true)

	assert.Equal(t, http.StatusAccepted, w.Code)

	var out map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), "body=%q", w.Body.String())
	assert.Equal(t, true, out["ok"])
}
