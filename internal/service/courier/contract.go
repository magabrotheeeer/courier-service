//go:generate mockgen -source=contract.go -destination=contract_mock.go -package=courierservice
package courierservice

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type courierRepository interface {
	GetCourier(ctx context.Context, id int64) (*models.Courier, error)
	ListCouriers(ctx context.Context) ([]*models.Courier, error)
	CreateCourier(ctx context.Context, model *models.Courier) (int, error)
	UpdateCourier(ctx context.Context, model *models.CourierUpdate) error
	FindAvailableCourierWithMinCompleted(ctx context.Context) (int, error)
}

type tx interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
