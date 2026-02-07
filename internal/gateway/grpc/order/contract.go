package ordergrpc

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/grpc"
)

type client interface {
	GetOrders(ctx context.Context, in *proto.GetOrdersRequest, opts ...grpc.CallOption) (*proto.GetOrdersResponse, error)
	GetOrderById(ctx context.Context, in *proto.GetOrderByIdRequest, opts ...grpc.CallOption) (*proto.GetOrderByIdResponse, error)
}

type retryExecutor interface {
	ExecuteWithCallback(fn func() error, onRetry func(attempt int, err error, delay time.Duration)) error
}
