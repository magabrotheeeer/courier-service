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

	// моки
	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	// входные данные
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
				// дедлайн ≈ сейчас + 15 минут, допустим погрешность 2с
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

func TestDeliveryAssign_CreateDeliveryErr(t *testing.T) {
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
		dr.EXPECT().CreateDelivery(gomock.Any(), gomock.Any()).Return(0, errors.New("create")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryUnassign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	orderID := "ord-77"
	stored := &models.Delivery{
		CourierID: 42,
		OrderID:   orderID,
		Deadline:  time.Now().Add(-time.Hour),
	}

	gomock.InOrder(
		dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), orderID).Return(stored, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, u *models.CourierUpdate) error {
				if u.ID != stored.CourierID {
					t.Fatalf("UpdateCourier wrong id: %d", u.ID)
				}
				if u.Status == nil || *u.Status != models.StatusAvailable {
					t.Fatalf("UpdateCourier wrong status: %#v", u.Status)
				}
				return nil
			},
		),
		dr.EXPECT().DeleteDelivery(gomock.Any(), orderID).Return(nil),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	got, err := svc.DeliveryUnassign(context.Background(), orderID)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got == nil || got.OrderID != orderID || got.CourierID != stored.CourierID {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestDeliveryUnassign_FindDeliveryErr(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "x").Return(nil, errors.New("nf"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryUnassign(context.Background(), "x")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryUnassign_UpdateCourierErr(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	orderID := "o-9"
	stored := &models.Delivery{CourierID: 11, OrderID: orderID}

	gomock.InOrder(
		dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), orderID).Return(stored, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(errors.New("upd")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryUnassign(context.Background(), orderID)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestDeliveryUnassign_DeleteErr(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	orderID := "o-10"
	stored := &models.Delivery{CourierID: 5, OrderID: orderID}

	gomock.InOrder(
		dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), orderID).Return(stored, nil),
		cr.EXPECT().UpdateCourier(gomock.Any(), gomock.Any()).Return(nil),
		dr.EXPECT().DeleteDelivery(gomock.Any(), orderID).Return(errors.New("del")),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryUnassign(context.Background(), orderID)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestChangeStatusCourier_Propagates(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	dr.EXPECT().ChangeStatusCourier(gomock.Any()).Return(int64(3), nil)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	n, err := svc.ChangeStatusCourier(context.Background())
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if n != 3 {
		t.Fatalf("want 3 rows affected, got %d", n)
	}
}
