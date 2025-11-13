package errs

import (
	"errors"
	"fmt"
)

var (
	ErrInvalid  = errors.New("invalid")   // 400
	ErrNotFound = errors.New("not_found") // 404
	ErrConflict = errors.New("conflict")  // 409
)

type ValidationError struct {
	Field  string
	Reason error
}

func (e *ValidationError) Error() string {
	if e.Reason != nil {
		return fmt.Sprintf("%s: %v", e.Field, e.Reason)
	}
	return e.Field
}

func (e *ValidationError) Unwrap() error { return ErrInvalid }

func Invalid(field string, cause error) error {
	return &ValidationError{Field: field, Reason: cause}
}
