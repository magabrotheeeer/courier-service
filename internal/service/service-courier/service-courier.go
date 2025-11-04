package service

import (
	"context"
	"log/slog"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type ServiceCourier struct {
	storage Storage
	logger  *slog.Logger
}

type Storage interface {
	GetCourier(ctx context.Context, id int64) (*models.CourierResponse, error)
	ListCouriers(ctx context.Context) ([]*models.CourierResponse, error)
	CreateCourier(ctx context.Context, model *models.CourierRequest) error
	UpdateCourier(ctx context.Context, model *models.CourierRequest) error
}

func NewServiceCourier(storage Storage, logger *slog.Logger) *ServiceCourier {
	return &ServiceCourier{
		storage: storage,
		logger:  logger,
	}
}

func (sc *ServiceCourier) GetCourier(ctx context.Context, id int64) (*models.CourierResponse, error) {
	return sc.storage.GetCourier(ctx, id)
}

func (sc *ServiceCourier) ListCouriers(ctx context.Context) ([]*models.CourierResponse, error) {
	return sc.storage.ListCouriers(ctx)
}

func (sc *ServiceCourier) CreateCourier(ctx context.Context, model *models.CourierRequest) error {
	return sc.CreateCourier(ctx, model)
}
func (sc *ServiceCourier) UpdateCourier(ctx context.Context, model *models.CourierRequest) error {
	return sc.storage.UpdateCourier(ctx, model)
}
