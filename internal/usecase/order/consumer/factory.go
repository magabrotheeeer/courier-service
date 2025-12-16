package orderconsumerusecase

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type cancelledCourier struct {
	ds deliveryService
}

func (c cancelledCourier) Process(ctx context.Context, orderID string) error {
	_, err := c.ds.DeliveryUnassign(ctx, orderID)
	return err
}

type createdCourier struct {
	ds deliveryService
}

func (c createdCourier) Process(ctx context.Context, orderID string) error {
	_, err := c.ds.DeliveryAssign(ctx, orderID)
	return err
}

type completedCourier struct {
	ds deliveryService
}

func (c completedCourier) Process(ctx context.Context, orderID string) error {
	err := c.ds.DeliveryComplete(ctx, orderID)
	return err
}

type ProcessStatusFactory struct {
	ds deliveryService
}

func NewFactory(ds deliveryService) *ProcessStatusFactory {
	return &ProcessStatusFactory{
		ds: ds,
	}
}

func (psf *ProcessStatusFactory) For(t models.OrderStatus) ChangeStatus {
	switch t {
	case models.StatusCancelled:
		return cancelledCourier{psf.ds}
	case models.StatusCompleted:
		return completedCourier{psf.ds}
	case models.StatusCreated:
		return createdCourier{psf.ds}
	default:
		return nil
	}
}
