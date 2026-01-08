package orderconsumerusecase

import (
	"context"
	"fmt"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type OrderConsumerUsecase struct {
	psf     processStatusFactory
	gateway gateway
}

func New(psf processStatusFactory, gateway gateway) *OrderConsumerUsecase {
	return &OrderConsumerUsecase{
		psf:     psf,
		gateway: gateway,
	}
}

func (ocu *OrderConsumerUsecase) Process(ctx context.Context, order models.Order) error {
	actual, err := ocu.gateway.GetOrderById(ctx, order.OrderID)
	if err != nil {
		return fmt.Errorf("gateway getorderbyid: %v", err)
	}
	if actual.Status != order.Status {
		return fmt.Errorf("status was changed, %s -> %s", actual.Status, order.Status)
	}
	cs := ocu.psf.For(order.Status)
	if cs == nil {
		return fmt.Errorf("unknown order status: %s", order.Status)
	}
	return cs.Process(ctx, order.OrderID)
}
