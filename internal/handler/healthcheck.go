package handler

import (
	"net/http"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
)

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func ping(w http.ResponseWriter, r *http.Request) {
	response.WriteText(w, http.StatusOK, "message", "pong")
}
