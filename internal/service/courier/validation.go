package courierservice

import (
	"strings"
	"unicode"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func validateCourier(model *models.Courier) error {
	if strings.TrimSpace(model.Name) == "" {
		return errs.Invalid("name", ErrNameRequired)
	}
	if err := validateNumber(model.Phone); err != nil {
		return err
	}
	if !validateStatus(model.Status) {
		return errs.Invalid("status", ErrInvalidStatus)
	}

	return nil
}

func validateCourierUpdate(u *models.CourierUpdate) error {
	if u.ID <= 0 {
		return errs.Invalid("id", ErrIDRequired)
	}
	if u.Name == nil && u.Phone == nil && u.Status == nil && u.Transport == nil {
		return errs.Invalid("body", ErrNoFieldsToUpdate)
	}

	if u.Name != nil {
		if strings.TrimSpace(*u.Name) == "" {
			return errs.Invalid("name", ErrNameRequired)
		}
	}

	if u.Phone != nil {
		if err := validateNumber(*u.Phone); err != nil {
			return err
		}
	}

	if u.Status != nil {
		if !validateStatus(*u.Status) {
			return errs.Invalid("status", ErrInvalidStatus)
		}
	}

	if u.Transport != nil {
		if !validateTransport(*u.Transport) {
			return errs.Invalid("transport", ErrInvalidTransport)
		}
	}

	return nil
}

func validateStatus(status models.CourierStatus) bool {
	switch status {
	case models.StatusAvailable, models.StatusBusy, models.StatusPaused:
		return true
	default:
		return false
	}
}

func validateTransport(transport models.TransportType) bool {
	switch transport {
	case models.TransportCar, models.TransportScooter, models.TransportOnFoot:
		return true
	default:
		return false
	}
}

func validateNumber(phone string) error {
	const field = "phone"

	phone = strings.TrimSpace(phone)

	if len(phone) != 12 {
		return errs.Invalid(field, ErrPhoneLength)
	}
	if phone[0] != '+' {
		return errs.Invalid(field, ErrPhoneFirstSymbol)
	}
	for _, r := range phone[1:] {
		if !unicode.IsDigit(r) {
			return errs.Invalid(field, ErrPhoneDigitsOnly)
		}
	}
	return nil
}

func validateID(id int64) error {
	if id <= 0 {
		return errs.Invalid("id", ErrIDRequired)
	}
	return nil
}
