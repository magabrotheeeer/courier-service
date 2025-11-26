package deliveryservice

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type DeliveryRepository interface {
	CreateDelivery(ctx context.Context, mod *models.Delivery) (int, error)
	DeleteDelivery(ctx context.Context, orderID string) error
	FindDeliveryByOrderID(ctx context.Context, orderID string) (*models.Delivery, error)
	ChangeStatusCourier(ctx context.Context) (int64, error)
}

type Tx interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}