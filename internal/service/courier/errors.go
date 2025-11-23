package courierservice

import "errors"

var (
	ErrIDRequired       = errors.New("id must be positive")
	ErrNoFieldsToUpdate = errors.New("at least one field must be provided")
	ErrPhoneFirstSymbol = errors.New("phone must start with '+''")
	ErrPhoneLength      = errors.New("phone must be 12 characters")
	ErrPhoneDigitsOnly  = errors.New("phone must contain only digits after '+'")
	ErrInvalidStatus    = errors.New("status must be one of: 'available', 'busy', 'paused'")
	ErrNameRequired     = errors.New("name must not be blank")
	ErrInvalidTransport = errors.New("status must be one of: 'on_foot', 'car', 'scooter'")
)
