package service

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type ServiceCourier struct {
	storage Storage
}

type Storage interface {
	GetCourier(ctx context.Context, id int64) (*models.Courier, error)
	ListCouriers(ctx context.Context) ([]*models.Courier, error)
	CreateCourier(ctx context.Context, model *models.Courier) error
	UpdateCourier(ctx context.Context, model *models.CourierUpdate) error
}

func NewServiceCourier(storage Storage) *ServiceCourier {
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
	return sc.storage.CreateCourier(ctx, model)
}
func (sc *ServiceCourier) UpdateCourier(ctx context.Context, model *models.CourierUpdate) error {
	return sc.storage.UpdateCourier(ctx, model)
}
