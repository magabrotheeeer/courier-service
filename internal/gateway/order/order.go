package ordergateway

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGateway struct {
	client client
}

func New(client client) *OrderGateway {
	return &OrderGateway{client: client}
}

func (od *OrderGateway) GetOrders(ctx context.Context, from time.Time) (*proto.GetOrdersResponse, error) {
	res, err := od.client.GetOrders(ctx, &proto.GetOrdersRequest{
		From: timestamppb.New(from),
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (od *OrderGateway) GetOrderById(ctx context.Context, id string) (*proto.GetOrderByIdResponse, error) {
	res, err := od.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{
		Id: id,
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}