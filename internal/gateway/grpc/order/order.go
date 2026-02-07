package ordergrpc

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/retry"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGateway struct {
	client client
	re     retryExecutor
}

func New(client client) *OrderGateway {
	retryConfig := retry.RetryConfig{
		MaxAttempts: 5,
		Strategy:    retry.NewExponentialBackoff(100*time.Millisecond, 5*time.Second, 2.0),
	}
	return &OrderGateway{
		client: client,
		re:     retry.NewRetryExecutor(retryConfig),
	}
}

func (g *OrderGateway) GetOrders(ctx context.Context, from time.Time) ([]models.Order, error) {
	var attempts int
	var result *proto.GetOrdersResponse
	err := g.re.ExecuteWithCallback(
		func() error {
			attempts++
			res, err := g.client.GetOrders(ctx, &proto.GetOrdersRequest{
				From: timestamppb.New(from),
			})
			if err != nil {
				return err
			}
			result = res
			return nil
		},
		func(attempt int, err error, delay time.Duration) {
		},
	)
	if err != nil {
		return nil, err
	}

	return toDomainOrderList(result.GetOrders()), nil
}

func (g *OrderGateway) GetOrderById(ctx context.Context, id string) (models.Order, error) {
	var attempts int
	var result *proto.GetOrderByIdResponse
	err := g.re.ExecuteWithCallback(
		func() error {
			attempts++
			res, err := g.client.GetOrderById(ctx, &proto.GetOrderByIdRequest{
				Id: id,
			})
			if err != nil {
				return err
			}
			result = res
			return nil
		},
		func(attempt int, err error, delay time.Duration) {
		},
	)

	if err != nil {
		return models.Order{}, err
	}
	return toDomainOrder(result.GetOrder()), nil
}
