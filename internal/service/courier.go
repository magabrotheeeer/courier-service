package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type ServiceCourier struct {
	storage CourierRepository
}

func NewServiceCourier(storage CourierRepository) *ServiceCourier {
	return &ServiceCourier{
		storage: storage,
	}
}

func (sc *ServiceCourier) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	return sc.storage.GetCourier(ctx, id)
}

func (sc *ServiceCourier) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	return sc.storage.ListCouriers(ctx)
}

func (sc *ServiceCourier) CreateCourier(ctx context.Context, model *models.Courier) error {
	if err := validateCourier(model); err != nil {
		return err
	}
	if err := sc.storage.CreateCourier(ctx, model); err != nil {
		return err
	}
	return nil
}
func (sc *ServiceCourier) UpdateCourier(ctx context.Context, model *models.CourierUpdate) error {
	if err := validateCourierUpdate(model); err != nil {
		return err
	}
	if err := sc.storage.UpdateCourier(ctx, model); err != nil {
		return err
	}
	return nil
}

func validateCourier(model *models.Courier) error {
	if strings.TrimSpace(model.Name) == "" {
		return ErrNameRequierd
	}
	if err := validateNumber(model.Phone); err != nil {
		return err
	}
	if !validateStatus(model.Status) {
		return ErrInvalidStatus
	}

	return nil
}

func validateCourierUpdate(u *models.CourierUpdate) error {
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
		if err := validateNumber(*u.Phone); err != nil {
			return err
		}
	}

	if u.Status != nil {
		if !validateStatus(*u.Status) {
			return ErrInvalidStatus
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

func validateNumber(phone string) error {
	if phone[0] != '+' {
		return ErrPhoneFirstSymbol
	}
	if len(phone) != 12 {
		return ErrPhoneLength
	}
	if _, err := strconv.Atoi(phone[1:]); err != nil {
		return ErrPhoneDigitsOnly
	}
	return nil
}
