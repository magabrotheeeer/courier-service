package orderconsumerusecase

import (
	"context"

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
		return err
	}
	if actual.Status != order.Status {
		return nil
	}
	cs := ocu.psf.For(order.Status)
	return cs.Process(ctx, order.OrderID)
}
