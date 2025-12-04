package errs_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appErrs "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
)

func TestInvalid_ConstructsValidationError(t *testing.T) {
	t.Parallel()

	cause := errors.New("must be positive")
	err := appErrs.Invalid("id", cause)

	var ve *appErrs.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "id", ve.Field)

	assert.ErrorIs(t, err, appErrs.ErrInvalid)
	assert.False(t, errors.Is(err, appErrs.ErrNotFound))
	assert.False(t, errors.Is(err, appErrs.ErrConflict))

	assert.Equal(t, "id: must be positive", ve.Error())
}

func TestValidationError_ErrorWithoutReason(t *testing.T) {
	t.Parallel()

	ve := &appErrs.ValidationError{Field: "phone", Reason: nil}
	assert.Equal(t, "phone", ve.Error())
	assert.ErrorIs(t, ve, appErrs.ErrInvalid)
}

func TestInvalid_DistinctInstancesButSameUnwrap(t *testing.T) {
	t.Parallel()

	e1 := appErrs.Invalid("name", errors.New("required"))
	e2 := appErrs.Invalid("name", errors.New("required"))

	assert.NotSame(t, e1, e2)
	assert.ErrorIs(t, e1, appErrs.ErrInvalid)
	assert.ErrorIs(t, e2, appErrs.ErrInvalid)
}

func TestSentinelValues(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "invalid", appErrs.ErrInvalid.Error())
	assert.Equal(t, "not_found", appErrs.ErrNotFound.Error())
	assert.Equal(t, "conflict", appErrs.ErrConflict.Error())
}
