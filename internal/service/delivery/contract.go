//go:generate mockgen -source=contract.go -destination=contract_mock.go -package=deliveryservice
package deliveryservice

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type deliveryRepository interface {
	CreateDelivery(ctx context.Context, mod *models.Delivery) (int, error)
	DeleteDelivery(ctx context.Context, orderID string) error
	FindDeliveryByOrderID(ctx context.Context, orderID string) (*models.Delivery, error)
	FindExpiredBusyCouriers(ctx context.Context, now time.Time) ([]int64, error)
	SetCouriersAvailableByIDs(ctx context.Context, ids []int64, now time.Time) (int64, error)
	FindCourierIDByOrderID(ctx context.Context, orderID string) (int64, error)
}

type tx interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type courierRepository interface {
	GetCourier(ctx context.Context, id int64) (*models.Courier, error)
	UpdateCourier(ctx context.Context, model *models.CourierUpdate) error
	FindAvailableCourierWithMinCompleted(ctx context.Context) (int, error)
}

type deliveryTimeFactory interface {
	For(t models.TransportType) (DeliveryTime)
}

type DeliveryTime interface {
	Deadline(now time.Time) time.Time
}
