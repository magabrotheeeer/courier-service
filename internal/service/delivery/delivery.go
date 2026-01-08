package deliveryservice

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type DeliveryService struct {
	dr      deliveryRepository
	cr      courierRepository
	txm     tx
	factory deliveryTimeFactory
}

func New(dr deliveryRepository, cr courierRepository, txm tx, factory deliveryTimeFactory) *DeliveryService {
	return &DeliveryService{
		dr:      dr,
		cr:      cr,
		txm:     txm,
		factory: factory,
	}
}

func (ds *DeliveryService) DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error) {
	var result models.Delivery
	err := ds.txm.Do(ctx, func(ctx context.Context) error {
		// поиск курьера с наименьшим количеством выполненных заказов + status available
		id, err := ds.cr.FindAvailableCourierWithMinCompleted(ctx)
		if err != nil {
			return err
		}
		// получаю саму модель
		courier, err := ds.cr.GetCourier(ctx, int64(id))
		if err != nil {
			return err
		}
		courier.Status = models.StatusBusy

		// обновляю статус
		err = ds.cr.UpdateCourier(ctx, &models.CourierUpdate{
			ID:     courier.ID,
			Status: &courier.Status,
		})
		if err != nil {
			return err
		}

		tr := ds.factory.For(courier.Transport)

		result.Deadline = tr.Deadline(time.Now().UTC())
		result.CourierID = courier.ID
		result.OrderID = orderID
		result.Transport = courier.Transport

		_, err = ds.dr.CreateDelivery(ctx, &result)
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (ds *DeliveryService) DeliveryUnassign(ctx context.Context, orderID string) (*models.Delivery, error) {
	var res *models.Delivery

	err := ds.txm.Do(ctx, func(ctx context.Context) error {
		del, err := ds.dr.FindDeliveryByOrderID(ctx, orderID)
		if err != nil {
			return err
		}
		s := models.StatusAvailable
		if err = ds.cr.UpdateCourier(ctx, &models.CourierUpdate{
			ID:     del.CourierID,
			Status: &s,
		}); err != nil {
			return err
		}

		if err = ds.dr.DeleteDelivery(ctx, orderID); err != nil {
			return err
		}

		res = &models.Delivery{
			CourierID: del.CourierID,
			OrderID:   del.OrderID,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (ds *DeliveryService) ChangeStatusCourier(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	var res int64
	err := ds.txm.Do(ctx, func(ctx context.Context) error {
		ids, err := ds.dr.FindExpiredBusyCouriers(ctx, now)
		if err != nil {
			return err
		}
		res, err = ds.dr.SetCouriersAvailableByIDs(ctx, ids, now)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return res, nil
}

func (ds *DeliveryService) DeliveryComplete(ctx context.Context, orderID string) (error) {
	now := time.Now().UTC()	
	err := ds.txm.Do(ctx, func(ctx context.Context) error {
		id, err := ds.dr.FindCourierIDByOrderID(ctx, orderID)
		if err != nil {
			return err
		}
		_, err = ds.dr.SetCouriersAvailableByIDs(ctx, []int64{id}, now)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

