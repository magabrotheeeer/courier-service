//go:generate mockgen -source=contract.go -destination=contract_mock.go -package=ordergrpcusecase
package ordergrpcusecase

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type gateway interface {
	GetOrders(ctx context.Context, from time.Time) ([]models.Order, error)
}

type deliveryService interface {
	DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error)
}
