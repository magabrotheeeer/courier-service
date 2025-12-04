package scheduler

import "context"

type deliveryService interface {
	ChangeStatusCourier(ctx context.Context) (int64, error)
}
