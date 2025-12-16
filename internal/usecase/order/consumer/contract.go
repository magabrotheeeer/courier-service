package orderconsumerusecase

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type deliveryService interface {
	DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error)
	DeliveryUnassign(ctx context.Context, orderID string) (*models.Delivery, error)
	DeliveryComplete(ctx context.Context, orderID string) (error)
}

type processStatusFactory interface {
	For(t models.OrderStatus) ChangeStatus
}

type ChangeStatus interface {
	Process(ctx context.Context, orderID string) error
}

type gateway interface {
	GetOrderById(ctx context.Context, id string) (models.Order, error)
}