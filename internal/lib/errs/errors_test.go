package errs_test

import (
	"errors"
	"testing"

	appErrs "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
)

func TestInvalid_ConstructsValidationError(t *testing.T) {
	t.Parallel()

	cause := errors.New("must be positive")
	err := appErrs.Invalid("id", cause)

	var ve *appErrs.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidationError, got %T", err)
	}
	if ve.Field != "id" {
		t.Fatalf("Field mismatch: got %q want %q", ve.Field, "id")
	}
	if !errors.Is(err, appErrs.ErrInvalid) {
		t.Fatalf("errors.Is(..., ErrInvalid) = false, want true")
	}
	if errors.Is(err, appErrs.ErrNotFound) || errors.Is(err, appErrs.ErrConflict) {
		t.Fatalf("err must not match other sentinels")
	}

	got := ve.Error()
	want := "id: must be positive"
	if got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestValidationError_ErrorWithoutReason(t *testing.T) {
	t.Parallel()

	ve := &appErrs.ValidationError{Field: "phone", Reason: nil}
	if ve.Error() != "phone" {
		t.Fatalf("Error() = %q, want %q", ve.Error(), "phone")
	}
	if !errors.Is(ve, appErrs.ErrInvalid) {
		t.Fatalf("errors.Is(ve, ErrInvalid) = false, want true")
	}
}

func TestInvalid_DistinctInstancesButSameUnwrap(t *testing.T) {
	t.Parallel()

	e1 := appErrs.Invalid("name", errors.New("required"))
	e2 := appErrs.Invalid("name", errors.New("required"))

	if e1 == e2 {
		t.Fatalf("expected different instances")
	}
	if !errors.Is(e1, appErrs.ErrInvalid) || !errors.Is(e2, appErrs.ErrInvalid) {
		t.Fatalf("both must unwrap to ErrInvalid")
	}
}

func TestSentinelValues(t *testing.T) {
	t.Parallel()

	if appErrs.ErrInvalid.Error() != "invalid" {
		t.Fatalf("ErrInvalid text changed: %q", appErrs.ErrInvalid.Error())
	}
	if appErrs.ErrNotFound.Error() != "not_found" {
		t.Fatalf("ErrNotFound text changed: %q", appErrs.ErrNotFound.Error())
	}
	if appErrs.ErrConflict.Error() != "conflict" {
		t.Fatalf("ErrConflict text changed: %q", appErrs.ErrConflict.Error())
	}
}
