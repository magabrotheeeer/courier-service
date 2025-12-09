package common

import (
	"net/http"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
)

func Ping(w http.ResponseWriter, r *http.Request) {
	response.WriteText(w, http.StatusOK, "message", "pong")
}
