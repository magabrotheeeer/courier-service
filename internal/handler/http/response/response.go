package response

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrorEncodeData = errors.New("failed to encode data")
)

func WriteData(w http.ResponseWriter, statusCode int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return ErrorEncodeData
	}
	return nil
}

func WriteText(w http.ResponseWriter, statusCode int, key string, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(map[string]any{
		key: value,
	}); err != nil {
		return ErrorEncodeData
	}
	return nil
}
