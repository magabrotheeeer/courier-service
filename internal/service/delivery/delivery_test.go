package deliveryservice

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	cmocks "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
)

type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func newCtrl(t *testing.T) *gomock.Controller {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return ctrl
}

func TestDeliveryAssign_OK(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
				require.Equal(t, courier.ID, u.ID, "wrong courier id")
				require.NotNil(t, u.Status, "status must be set")
				assert.Equal(t, models.StatusBusy, *u.Status)
				return nil
			},
		),
		dr.EXPECT().CreateDelivery(gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, d *models.Delivery) (int, error) {
				assert.Equal(t, courier.ID, d.CourierID)
				assert.Equal(t, orderID, d.OrderID)
				assert.Equal(t, courier.Transport, d.Transport)

				now := time.Now().UTC()
				require.WithinDuration(t, now.Add(15*time.Minute), d.Deadline, 2*time.Second)

				return 123, nil
			},
		),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})

	got, err := svc.DeliveryAssign(context.Background(), orderID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, courier.ID, got.CourierID)
	assert.Equal(t, orderID, got.OrderID)
	assert.Equal(t, courier.Transport, got.Transport)
}

func TestDeliveryAssign_FindCourierErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(0, errors.New("no courier"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	require.Error(t, err)
}

func TestDeliveryAssign_GetCourierErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	cr.EXPECT().FindAvailableCourierWithMinCompleted(gomock.Any()).Return(7, nil)
	cr.EXPECT().GetCourier(gomock.Any(), int64(7)).Return(nil, errors.New("db"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryAssign(context.Background(), "o-1")
	require.Error(t, err)
}

func TestDeliveryAssign_UpdateCourierErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
	require.Error(t, err)
}

func TestDeliveryAssign_CreateDeliveryErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
	require.Error(t, err)
}

func TestDeliveryUnassign_OK(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
				require.Equal(t, stored.CourierID, u.ID)
				require.NotNil(t, u.Status)
				assert.Equal(t, models.StatusAvailable, *u.Status)
				return nil
			},
		),
		dr.EXPECT().DeleteDelivery(gomock.Any(), orderID).Return(nil),
	)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	got, err := svc.DeliveryUnassign(context.Background(), orderID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, orderID, got.OrderID)
	assert.Equal(t, stored.CourierID, got.CourierID)
}

func TestDeliveryUnassign_FindDeliveryErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	dr.EXPECT().FindDeliveryByOrderID(gomock.Any(), "x").Return(nil, errors.New("nf"))

	svc := NewDeliveryService(dr, cr, fakeTx{})
	_, err := svc.DeliveryUnassign(context.Background(), "x")
	require.Error(t, err)
}

func TestDeliveryUnassign_UpdateCourierErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
	require.Error(t, err)
}

func TestDeliveryUnassign_DeleteErr(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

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
	require.Error(t, err)
}

func TestChangeStatusCourier_Propagates(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)

	dr := NewMockDeliveryRepository(ctrl)
	cr := cmocks.NewMockCourierRepository(ctrl)

	dr.EXPECT().ChangeStatusCourier(gomock.Any()).Return(int64(3), nil)

	svc := NewDeliveryService(dr, cr, fakeTx{})
	n, err := svc.ChangeStatusCourier(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(3), n)
}
