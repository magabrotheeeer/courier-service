// все функции этого пакета используются именно в таком виде,
// чтобы соотвествовать условию задания. Как только в домашних задания сформируются
// стандарты для вывода ответа клиенту, я переделаю данный пакет.
package response

import (
	"encoding/json"
	"net/http"
)

// одинаковый код для функций WriteError и WriteSuccess используется, чтобы разделить их,
// и явно использовать для повышения читаемости кода
func WriteError(w http.ResponseWriter, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

func WriteSuccessWithData(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func WriteSuccess(w http.ResponseWriter, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

func WriteSuccessText(w http.ResponseWriter, statusCode int, key string, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]any{
		key: value,
	})
}
