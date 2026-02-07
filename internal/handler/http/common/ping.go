package commonhttp

import (
	"net/http"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/response"
)

func Ping(w http.ResponseWriter, r *http.Request) {
	_ = response.WriteText(w, http.StatusOK, "message", "pong")
}
