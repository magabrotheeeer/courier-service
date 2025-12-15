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
    return od.client.GetOrders(ctx, &proto.GetOrdersRequest{
        From: timestamppb.New(from),
    })
}
func (od *OrderGateway) GetOrderById(ctx context.Context, id string) (*proto.GetOrderByIdResponse, error) {
	return od.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{
		Id: id,
	})
}