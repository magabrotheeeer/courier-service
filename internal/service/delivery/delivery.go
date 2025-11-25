package deliveryservice

import (
	"context"
	"time"

	dtf "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/deliverytimefactory"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	courierservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
)

type DeliveryService struct {
	dr  deliveryRepository
	cr  courierservice.CourierRepository
	txm *tx.Manager
}

func NewDeliveryService(dr deliveryRepository, cr courierservice.CourierRepository, txm *tx.Manager) *DeliveryService {
	return &DeliveryService{
		dr:  dr,
		cr:  cr,
		txm: txm,
	}
}

func (ds *DeliveryService) DeliveryAssign(ctx context.Context, orderID string) (*models.Delivery, error) {
	var del models.Delivery
	err := ds.txm.Do(ctx, func(ctx context.Context) error {
		// поиск курьера с наименьшим количеством выполненных заказов + status available
		id, err := ds.cr.FindAvailableCourierWithMinCompleted(ctx)
		if err != nil {
			return err
		}
		// получаю саму модель
		courier, err := ds.cr.GetCourier(ctx, int64(id))
		courier.Status = models.StatusBusy
		updateCourier := models.CourierUpdate{
			ID:     courier.ID,
			Status: &courier.Status,
		}

		// обновляю статус
		err = ds.cr.UpdateCourier(ctx, &updateCourier)
		if err != nil {
			return err
		}
		// увеличиваю счетчик выполненных заказов
		if err = ds.cr.IncrementCompletedDeliveriesTotal(ctx, courier.ID); err != nil {
			return err
		}

		deliveryTime := dtf.NewDeliveryTimeFactory()
		tr, err := deliveryTime.For(courier.Transport)
		if err != nil {
			return err
		}

		del.Deadline = tr.Deadline(time.Now().UTC())
		del.CourierID = courier.ID
		del.OrderID = orderID
		del.Transport = courier.Transport

		_, err = ds.dr.CreateDelivery(ctx, &del)
		if err != nil {
			return err
		}
		return nil

	})

	if err != nil {
		return nil, err
	}

	return &del, nil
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
	return ds.dr.ChangeStatusCourier(ctx)
}
