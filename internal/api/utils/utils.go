package utils

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

var (
	ErrNumberFirstSymbol = errors.New("number should start from '+'")
	ErrNumberLen         = errors.New("number length should be 12")
	ErrNumberDigits      = errors.New("number should contain only digits")
	ErrStatus            = errors.New("status of courier can be only 'available', 'busy', 'paused'")
	ErrName              = errors.New("name should have at least 1 symbol")
)

func ValidateModelCourier(model *models.CourierRequest) error {
	if strings.TrimSpace(model.Name) == "" {
		return ErrName
	}
	if len(model.Phone) != 12 {
		return ErrNumberLen
	}
	if model.Phone[0] != '+' {
		return ErrNumberFirstSymbol
	}
	if _, err := strconv.Atoi(model.Phone[1:]); err != nil {
		return ErrNumberDigits
	}
	if !validateStatus(model.Status) {
		return ErrStatus
	}

	return nil
}

// выделено в отдельную функцию, так как в будущем может быть дополнительная логика по статусам
func validateStatus(status string) bool {
	switch status {
	case "available", "busy", "paused":
		return true
	default:
		return false
	}
}
