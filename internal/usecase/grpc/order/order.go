package ordergrpcusecase

import (
	"context"
	"fmt"
	"time"
)

type OrderGRPCUsecase struct {
	gw     gateway
	ds     deliveryService
	cursor time.Time
}

func New(gw gateway, ds deliveryService, interval time.Duration) *OrderGRPCUsecase {
	now := time.Now().UTC()
	return &OrderGRPCUsecase{
		gw:     gw,
		ds:     ds,
		cursor: now.Add(-interval),
	}
}

func (ou *OrderGRPCUsecase) ProcessAssignCourier(ctx context.Context) error {
	from := ou.cursor

	orders, err := ou.gw.GetOrders(ctx, from)
	if err != nil {
		return fmt.Errorf("get orders: fetch orders: %v", err.Error())
	}
	if len(orders) == 0 {
		return nil
	}

	maxCreated := ou.cursor
	for _, o := range orders {
		if _, err := ou.ds.DeliveryAssign(ctx, o.ID); err != nil {
			continue
		}

		if o.CreatedAt.After(maxCreated) {
			maxCreated = o.CreatedAt
		}
	}

	ou.cursor = maxCreated.Add(time.Nanosecond)
	return nil
}
