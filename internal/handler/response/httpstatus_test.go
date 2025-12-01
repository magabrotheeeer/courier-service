package response

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
)

func TestMapStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want int
	}{
		{
			name: "invalid (validation error)",
			err:  errs.Invalid("field", errors.New("reason")),
			want: http.StatusBadRequest,
		},
		{
			name: "not found",
			err:  errs.ErrNotFound,
			want: http.StatusNotFound,
		},
		{
			name: "conflict",
			err:  errs.ErrConflict,
			want: http.StatusConflict,
		},
		{
			name: "wrapped conflict",
			err:  fmt.Errorf("wrap: %w", errs.ErrConflict),
			want: http.StatusConflict,
		},
		{
			name: "unknown error -> 500",
			err:  errors.New("boom"),
			want: http.StatusInternalServerError,
		},
		{
			name: "nil error -> 500 (defensive)",
			err:  nil,
			want: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := MapStatus(tc.err)
			assert.Equal(t, tc.want, got)
		})
	}
}
