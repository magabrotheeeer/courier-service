package ordergrpc

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type retryGateway struct {
	inner       *OrderGateway
	maxRetries  int
	baseBackoff time.Duration
	metrics     *metrics.HTTPMetrics
}

func NewWithRetry(inner *OrderGateway, m *metrics.HTTPMetrics) *retryGateway {
	return &retryGateway{
		inner:       inner,
		maxRetries:  5,
		baseBackoff: 100 * time.Millisecond,
		metrics:     m,
	}
}

func (g *retryGateway) GetOrders(ctx context.Context, from time.Time) ([]models.Order, error) {
	var lastErr error

	for attempt := 0; attempt < g.maxRetries; attempt++ {
		res, err := g.inner.GetOrders(ctx, from)
		if err == nil {
			return res, nil
		}

		lastErr = err

		if !isResourceExhausted(err) || attempt == g.maxRetries-1 || ctx.Err() != nil {
			return nil, lastErr
		}

		g.incGatewayRetry()
		g.backoff(attempt)
	}

	return nil, lastErr
}

func (g *retryGateway) GetOrderById(ctx context.Context, id string) (models.Order, error) {
	var lastErr error

	for attempt := 0; attempt < g.maxRetries; attempt++ {
		res, err := g.inner.GetOrderById(ctx, id)
		if err == nil {
			return res, nil
		}

		lastErr = err

		if !isResourceExhausted(err) || attempt == g.maxRetries-1 || ctx.Err() != nil {
			return models.Order{}, lastErr
		}

		g.incGatewayRetry()
		g.backoff(attempt)
	}

	return models.Order{}, lastErr
}

func isResourceExhausted(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	return st.Code() == codes.ResourceExhausted
}

func (g *retryGateway) backoff(attempt int) {
	d := g.baseBackoff * (1 << attempt)
	time.Sleep(d)
}

func (g *retryGateway) incGatewayRetry() {
	if g.metrics != nil && g.metrics.GatewayRetries != nil {
		g.metrics.GatewayRetries.Inc()
	}
}
