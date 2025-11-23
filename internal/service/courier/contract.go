package courierservice

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type CourierRepository interface {
	GetCourier(ctx context.Context, id int64) (*models.Courier, error)
	ListCouriers(ctx context.Context) ([]*models.Courier, error)
	CreateCourier(ctx context.Context, model *models.Courier) (int, error)
	UpdateCourier(ctx context.Context, model *models.CourierUpdate) error
	FindAvailableCourierWithMinCompleted(ctx context.Context, status models.CourierStatus) (int, error)
	IncrementCompletedDeliveriesTotal(ctx context.Context, ID int) error
}
