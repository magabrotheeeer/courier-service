package courierservice

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
)

type CourierService struct {
	cr  CourierRepository
	txm *tx.Manager
}

func NewCourierService(cr CourierRepository, txm *tx.Manager) *CourierService {
	return &CourierService{
		cr:  cr,
		txm: txm,
	}
}

func (cs *CourierService) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return cs.cr.GetCourier(ctx, id)
}

func (cs *CourierService) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	return cs.cr.ListCouriers(ctx)
}

func (cs *CourierService) CreateCourier(ctx context.Context, model *models.Courier) (int, error) {
	if err := validateCourier(model); err != nil {
		return 0, err
	}
	return cs.cr.CreateCourier(ctx, model)
}
func (cs *CourierService) UpdateCourier(ctx context.Context, model *models.CourierUpdate) error {
	if err := validateCourierUpdate(model); err != nil {
		return err
	}
	return cs.cr.UpdateCourier(ctx, model)
}
