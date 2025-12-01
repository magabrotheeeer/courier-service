package deliveryhandler

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type deliveryService interface {
	DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error)
	DeliveryUnassign(ctx context.Context, orderID string) (*models.Delivery, error)
}
