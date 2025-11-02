package utils

import (
	"strconv"
	"strings"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func ValidateModelCourier(model *models.CourierRequest) bool {
	if model == nil {
		return false
	}
	if strings.TrimSpace(model.Name) == "" {
		return false
	}
	if len(strings.TrimSpace(model.Phone)) != 12 {
		return false
	}
	if model.Phone[0] != '+' {
		return false
	}
	if _, err := strconv.Atoi(model.Phone[1:]); err != nil {
		return false
	}
	if !validateStatus(model.Status) {
		return false
	}

	return true
}

// выделено в отдельную функцию, так как в будущем может быть дополнительная логика по статусам
func validateStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case "available", "busy", "paused":
		return true
	default:
		return false
	}
}
