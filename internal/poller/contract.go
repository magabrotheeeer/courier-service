package poller

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
)

type gateway interface {
	GetOrders(ctx context.Context, from time.Time) (*proto.GetOrdersResponse, error)
}

type deliveryService interface {
	DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error)
}
