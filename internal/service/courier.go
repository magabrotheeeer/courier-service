package service

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type ServiceCourier struct {
	repo courierRepository
}

func NewServiceCourier(repo courierRepository) *ServiceCourier {
	return &ServiceCourier{
		repo: repo,
	}
}

func (sc *ServiceCourier) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return sc.repo.GetCourier(ctx, id)
}

func (sc *ServiceCourier) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	return sc.repo.ListCouriers(ctx)
}

func (sc *ServiceCourier) CreateCourier(ctx context.Context, model *models.Courier) (int, error) {
	if err := validateCourier(model); err != nil {
		return 0, err
	}
	return sc.repo.CreateCourier(ctx, model)
}
func (sc *ServiceCourier) UpdateCourier(ctx context.Context, model *models.CourierUpdate) error {
	if err := validateCourierUpdate(model); err != nil {
		return err
	}
	return sc.repo.UpdateCourier(ctx, model)
}
