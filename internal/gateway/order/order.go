package ordergateway

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGateway struct {
	client client
}

func New(client client) *OrderGateway {
	return &OrderGateway{client: client}
}

func (g *OrderGateway) GetOrders(ctx context.Context, from time.Time) ([]models.Order, error) {
	res, err := g.client.GetOrders(ctx, &proto.GetOrdersRequest{
		From: timestamppb.New(from),
	})
	if err != nil {
		return nil, err
	}

	return toDomainOrderList(res.GetOrders()), nil
}

func (g *OrderGateway) GetOrderById(ctx context.Context, id string) (models.Order, error) {
	res, err := g.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{Id: id})
	if err != nil {
		return models.Order{}, err
	}
	return toDomainOrder(res.GetOrder()), nil
}
