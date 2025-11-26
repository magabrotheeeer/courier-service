package deliveryservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	cmocks "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
)

type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestDeliveryAssign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	orderID := "o-1"
	courier := &models.Courier{
		ID:        7,
		Name:      "John",
		Phone:     "+79991234567",
		Status:    models.StatusAvailable,
		Transport: models.TransportScooter, 
	}

	gomock.InOrder(
		cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(courier.ID, nil),
		cr.EXPECT().GetCourier(gomock.Any(), int64(courier.ID)).Return(courier, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, u *models.CourierUpdate) error {
				if u.ID != courier.ID {
					t.Fatalf("UpdateCourier wrong id: %d", u.ID)
				}
				if u.Status == nil || *u.Status != models.StatusBusy {
					t.Fatalf("UpdateCourier wrong status: %#v", u.Status)
				}
				return nil
			},
		),
		cr.EXPECT().IncrementCompletedDeliveriesTotal(gomock.Any(), courier.ID).Return(nil),
		dr.EXPECT().CreateDelivery(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, d *models.Delivery) (int, error) {
				if d.CourierID != courier.ID {
					t.Fatalf("CreateDelivery wrong courier id: %d", d.CourierID)
				}
				if d.OrderID != orderID {
					t.Fatalf("CreateDelivery wrong order: %s", d.OrderID)
				}
				if d.Transport != courier.Transport {
					t.Fatalf("CreateDelivery wrong transport: %s", d.Transport)
				}
				now := time.Now().UTC()
				exp := now.Add(15 * time.Minute)
				if diff := d.Deadline.Sub(exp); diff > 2*time.Second || diff < -2*time.Second {
					t.Fatalf("deadline mismatch. got=%s exp≈%s", d.Deadline, exp)
				}
				return 123, nil
			},
		),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})

	got, err := svc.DeliveryAssign(context.Background(), orderID)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got == nil || got.CourierID != courier.ID || got.OrderID != orderID || got.Transport != courier.Transport {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestDeliveryAssign_FindCourierErr(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(0, errors.New("no courier"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryAssign_GetCourierErr(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(7, nil)
	cr.EXPECT().GetCourier(gomock.Any(), int64(7)).Return(nil, errors.New("db"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryAssign_UpdateCourierErr(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	courier := &models.Courier{ID: 7, Transport: models.TransportCar, Status: models.StatusAvailable}

	gomock.InOrder(
		cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(7, nil),
		cr.EXPECT().GetCourier(gomock.Any(), int64(7)).Return(courier, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(errors.New("upd")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryAssign_IncrementErr(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	courier := &models.Courier{ID: 7, Transport: models.TransportOnFoot, Status: models.StatusAvailable}

	gomock.InOrder(
		cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(7, nil),
		cr.EXPECT().GetCourier(gomock.Any(), int64(7)).Return(courier, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(nil),
		cr.EXPECT().IncrementCompletedDeliveriesTotal(gomock.Any(), 7).Return(errors.New("inc")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryAssign_CreateDeliveryErr(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	courier := &models.Courier{ID: 7, Transport: models.TransportCar, Status: models.StatusAvailable}

	gomock.InOrder(
		cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(7, nil),
		cr.EXPECT().GetCourier(gomock.Any(), int64(7)).Return(courier, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(nil),
		cr.EXPECT().IncrementCompletedDeliveriesTotal(gomock.Any(), 7).Return(nil),
		dr.EXPECT().CreateDelivery(gomock.Any(), gomock.Any()).Return(0, errors.New("create")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

type fakeTxErr struct{}
func (fakeTxErr) Do(ctx context.Context, fn func(ctx context.Context) error) error { 
	return errors.New("tx begin") 
}

func TestDeliveryAssign_TxErr(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()
  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  svc := NewDeliveryService(dr, cr, fakeTxErr{})
  if _, err := svc.DeliveryAssign(context.Background(), "o-1"); err == nil {
    t.Fatalf("expected tx error")
  }
}

func TestDeliveryAssign_FactoryErr(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()
  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  bad := &models.Courier{ID: 1, Status: models.StatusAvailable, Transport: "unknown"}

  gomock.InOrder(
    cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(1, nil),
    cr.EXPECT().GetCourier(gomock.Any(), int64(1)).Return(bad, nil),
    cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(nil),
    cr.EXPECT().IncrementCompletedDeliveriesTotal(gomock.Any(), 1).Return(nil),
  )

  svc := NewDeliveryService(dr, cr, fakeTx{})
  if _, err := svc.DeliveryAssign(context.Background(), "o-1"); err == nil {
    t.Fatalf("expected error from factory")
  }
}

func TestChangeStatusCourier_OK(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()

  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  dr.EXPECT().ChangeStatusCourier(gomock.Any()).Return(int64(5), nil)

  svc := NewDeliveryService(dr, cr, fakeTx{})
  n, err := svc.ChangeStatusCourier(context.Background())
  if err != nil || n != 5 {
    t.Fatalf("got n=%d err=%v", n, err)
  }
}

func TestDeliveryUnassign_DeleteErr(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()

  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  del := &models.Delivery{CourierID: 42, OrderID: "o-1"}
  dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "o-1").Return(del, nil)
  cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(nil)
  dr.EXPECT().DeleteDelivery(gomock.Any(), "o-1").Return(errors.New("del"))

  svc := NewDeliveryService(dr, cr, fakeTx{})
  if _, err := svc.DeliveryUnassign(context.Background(), "o-1"); err == nil {
    t.Fatalf("expected error")
  }
}

func TestDeliveryUnassign_UpdateErr(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()

  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  del := &models.Delivery{CourierID: 42, OrderID: "o-1"}
  dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "o-1").Return(del, nil)
  cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(errors.New("upd"))

  svc := NewDeliveryService(dr, cr, fakeTx{})
  if _, err := svc.DeliveryUnassign(context.Background(), "o-1"); err == nil {
    t.Fatalf("expected error")
  }
}

func TestDeliveryUnassign_FindErr(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()

  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "o-1").Return(nil, errors.New("notfound"))

  svc := NewDeliveryService(dr, cr, fakeTx{})
  if _, err := svc.DeliveryUnassign(context.Background(), "o-1"); err == nil {
    t.Fatalf("expected error")
  }
}

func TestDeliveryUnassign_OK(t *testing.T) {
  t.Parallel()
  ctrl := gomock.NewController(t); defer ctrl.Finish()

  dr := NewMockDeliveryRepository(ctrl)
  cr := cmocks.NewMockCourierRepository(ctrl)

  del := &models.Delivery{CourierID: 42, OrderID: "o-1"}

  gomock.InOrder(
    dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "o-1").Return(del, nil),
    cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).DoAndReturn(
      func(_ context.Context, u *models.CourierUpdate) error {
        if u.ID != 42 { t.Fatalf("want id=42 got=%d", u.ID) }
        if u.Status == nil || *u.Status != models.StatusAvailable {
          t.Fatalf("want status=available got=%v", u.Status)
        }
        return nil
      }),
    dr.EXPECT().DeleteDelivery(gomock.Any(), "o-1").Return(nil),
  )

  svc := NewDeliveryService(dr, cr, fakeTx{})
  got, err := svc.DeliveryUnassign(context.Background(), "o-1")
  if err != nil { t.Fatalf("unexpected err: %v", err) }
  if got.CourierID != 42 || got.OrderID != "o-1" {
    t.Fatalf("unexpected res: %#v", got)
  }
}
