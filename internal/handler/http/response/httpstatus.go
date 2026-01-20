package response

import (
	"errors"
	"net/http"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
)

func MapStatus(err error) int {
	switch {
	case errors.Is(err, errs.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, errs.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, errs.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
