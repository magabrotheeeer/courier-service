package ordergateway

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/grpc"
	
)

type client interface {
	GetOrders(ctx context.Context, in *proto.GetOrdersRequest, opts ...grpc.CallOption) (*proto.GetOrdersResponse, error)
	GetOrderById(ctx context.Context, in *proto.GetOrderByIdRequest, opts ...grpc.CallOption) (*proto.GetOrderByIdResponse, error)
}
