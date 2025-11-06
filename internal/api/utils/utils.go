package utils

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

var (
	ErrIDRequired       = errors.New("id must be positive")
	ErrNoFieldsToUpdate = errors.New("at least one field must be provided")
	ErrPhoneFirstSymbol = errors.New("phone must start with '+''")
	ErrPhoneLength      = errors.New("phone must be 12 characters")
	ErrPhoneDigitsOnly  = errors.New("phone must contain only digits after '+'")
	ErrInvalidStatus    = errors.New("status must be one of: 'available', 'busy', 'paused'")
	ErrNameRequierd     = errors.New("name must not be blank")
)

func ValidateModelCourier(model *models.Courier) error {
	if strings.TrimSpace(model.Name) == "" {
		return ErrNameRequierd
	}
	if len(model.Phone) != 12 {
		return ErrPhoneLength
	}
	if model.Phone[0] != '+' {
		return ErrPhoneFirstSymbol
	}
	if _, err := strconv.Atoi(model.Phone[1:]); err != nil {
		return ErrPhoneDigitsOnly
	}
	if !validateStatus(model.Status) {
		return ErrInvalidStatus
	}

	return nil
}

// выделено в отдельную функцию, так как в будущем может быть дополнительная логика по статусам
func validateStatus(status models.CourierStatus) bool {
	switch status {
	case models.StatusAvailable, models.StatusBusy, models.StatusPaused:
		return true
	default:
		return false
	}
}

func ValidateCourierUpdate(u *models.CourierUpdate) error {
	if u.ID <= 0 {
		return ErrIDRequired
	}
	if u.Name == nil && u.Phone == nil && u.Status == nil {
		return ErrNoFieldsToUpdate
	}

	if u.Name != nil {
		if strings.TrimSpace(*u.Name) == "" {
			return ErrNameRequierd
		}
	}

	if u.Phone != nil {
		phone := *u.Phone
		if phone[0] != '+' {
			return ErrPhoneFirstSymbol
		}
		if len(phone) != 12 {
			return ErrPhoneLength
		}
		if _, err := strconv.Atoi(phone[1:]); err != nil {
			return ErrPhoneDigitsOnly
		}
	}

	if u.Status != nil {
		if !validateStatus(*u.Status) {
			return ErrInvalidStatus
		}
	}

	return nil
}
