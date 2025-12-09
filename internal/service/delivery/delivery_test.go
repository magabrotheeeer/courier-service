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
)

func newCtrl(t *testing.T) *gomock.Controller {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return ctrl
}

type deps struct {
	dr      *MockdeliveryRepository
	cr      *MockcourierRepository
	txm     *Mocktx
	factory *MockdeliveryTimeFactory
	dt      *MockDeliveryTime
}

func makeDeps(t *testing.T) deps {
	t.Helper()
	ctrl := newCtrl(t)

	return deps{
		dr:      NewMockdeliveryRepository(ctrl),
		cr:      NewMockcourierRepository(ctrl),
		txm:     NewMocktx(ctrl),
		factory: NewMockdeliveryTimeFactory(ctrl),
		dt:      NewMockDeliveryTime(ctrl),
	}
}

func stubTxExec(d deps) {
	d.txm.
		EXPECT().
		Do(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})
}

func stubFactory(d deps, transport models.TransportType, deadline time.Time) {
	d.factory.
		EXPECT().
		For(transport).
		Return(d.dt)

	d.dt.
		EXPECT().
		Deadline(gomock.Any()).
		Return(deadline)
}

func TestDeliveryService_DeliveryAssign_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name    string
		setup   func(t *testing.T, d deps, ctx context.Context, orderID string)
		check   func(t *testing.T, res *models.Delivery)
		wantErr error
	}

	cases := []tc{
		{
			name: "success",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 10
				courierID64 := int64(courierID)
				transport := models.TransportOnFoot
				fakeDeadline := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

				courier := &models.Courier{
					ID:        courierID,
					Status:    models.StatusAvailable,
					Transport: transport,
				}

				d.cr.
					EXPECT().
					FindAvailableCourierWithMinCompleted(gomock.Any()).
					Return(courierID, nil)

				d.cr.
					EXPECT().
					GetCourier(gomock.Any(), courierID64).
					Return(courier, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, upd *models.CourierUpdate) error {
						require.NotNil(t, upd)
						assert.Equal(t, courierID, upd.ID)
						require.NotNil(t, upd.Status)
						assert.Equal(t, models.StatusBusy, *upd.Status)
						return nil
					})

				stubFactory(d, transport, fakeDeadline)

				d.dr.
					EXPECT().
					CreateDelivery(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, mod *models.Delivery) (int, error) {
						require.NotNil(t, mod)
						assert.Equal(t, orderID, mod.OrderID)
						assert.Equal(t, courierID, mod.CourierID)
						assert.Equal(t, transport, mod.Transport)
						assert.True(t, mod.Deadline.Equal(fakeDeadline))
						return 1, nil
					})
			},
			check: func(t *testing.T, res *models.Delivery) {
				require.NotNil(t, res)
				assert.Equal(t, "order-1", res.OrderID)
				assert.Equal(t, 10, res.CourierID)
				assert.Equal(t, models.TransportOnFoot, res.Transport)
			},
		},
		{
			name: "error_find_available_courier",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				expected := errors.New("no available couriers")

				d.cr.
					EXPECT().
					FindAvailableCourierWithMinCompleted(gomock.Any()).
					Return(0, expected)
			},
			wantErr: errors.New("no available couriers"),
		},
		{
			name: "error_get_courier",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 11
				courierID64 := int64(courierID)
				expected := errors.New("courier not found")

				d.cr.
					EXPECT().
					FindAvailableCourierWithMinCompleted(gomock.Any()).
					Return(courierID, nil)

				d.cr.
					EXPECT().
					GetCourier(gomock.Any(), courierID64).
					Return(nil, expected)
			},
			wantErr: errors.New("courier not found"),
		},
		{
			name: "error_update_courier",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 12
				courierID64 := int64(courierID)
				transport := models.TransportScooter

				courier := &models.Courier{
					ID:        courierID,
					Status:    models.StatusAvailable,
					Transport: transport,
				}

				expected := errors.New("update failed")

				d.cr.
					EXPECT().
					FindAvailableCourierWithMinCompleted(gomock.Any()).
					Return(courierID, nil)

				d.cr.
					EXPECT().
					GetCourier(gomock.Any(), courierID64).
					Return(courier, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					Return(expected)
			},
			wantErr: errors.New("update failed"),
		},
		{
			name: "error_create_delivery",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 13
				courierID64 := int64(courierID)
				transport := models.TransportCar
				fakeDeadline := time.Date(2030, 2, 2, 0, 0, 0, 0, time.UTC)

				courier := &models.Courier{
					ID:        courierID,
					Status:    models.StatusAvailable,
					Transport: transport,
				}

				expected := errors.New("create failed")

				d.cr.
					EXPECT().
					FindAvailableCourierWithMinCompleted(gomock.Any()).
					Return(courierID, nil)

				d.cr.
					EXPECT().
					GetCourier(gomock.Any(), courierID64).
					Return(courier, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					Return(nil)

				stubFactory(d, transport, fakeDeadline)

				d.dr.
					EXPECT().
					CreateDelivery(gomock.Any(), gomock.Any()).
					Return(0, expected)
			},
			wantErr: errors.New("create failed"),
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)

			ctx := context.Background()
			orderID := "order-1"

			if c.setup != nil {
				c.setup(t, d, ctx, orderID)
			}

			svc := New(d.dr, d.cr, d.txm, d.factory)

			res, err := svc.DeliveryAssign(ctx, orderID)

			if c.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, c.wantErr.Error(), err.Error())
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			if c.check != nil {
				c.check(t, res)
			}
		})
	}
}

func TestDeliveryService_DeliveryUnassign_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name    string
		setup   func(t *testing.T, d deps, ctx context.Context, orderID string)
		check   func(t *testing.T, res *models.Delivery)
		wantErr error
	}

	cases := []tc{
		{
			name: "success",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 100

				found := &models.Delivery{
					OrderID:   orderID,
					CourierID: courierID,
				}

				d.dr.
					EXPECT().
					FindDeliveryByOrderID(gomock.Any(), orderID).
					Return(found, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					DoAndReturn(func(ctx context.Context, upd *models.CourierUpdate) error {
						require.NotNil(t, upd)
						assert.Equal(t, courierID, upd.ID)
						require.NotNil(t, upd.Status)
						assert.Equal(t, models.StatusAvailable, *upd.Status)
						return nil
					})

				d.dr.
					EXPECT().
					DeleteDelivery(gomock.Any(), orderID).
					Return(nil)
			},
			check: func(t *testing.T, res *models.Delivery) {
				require.NotNil(t, res)
				assert.Equal(t, "order-1", res.OrderID)
				assert.Equal(t, 100, res.CourierID)
			},
		},
		{
			name: "error_find_delivery",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				expected := errors.New("not found")
				d.dr.
					EXPECT().
					FindDeliveryByOrderID(gomock.Any(), orderID).
					Return(nil, expected)
			},
			wantErr: errors.New("not found"),
		},
		{
			name: "error_update_courier",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 200
				found := &models.Delivery{
					OrderID:   orderID,
					CourierID: courierID,
				}

				expected := errors.New("update failed")

				d.dr.
					EXPECT().
					FindDeliveryByOrderID(gomock.Any(), orderID).
					Return(found, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					Return(expected)
			},
			wantErr: errors.New("update failed"),
		},
		{
			name: "error_delete_delivery",
			setup: func(t *testing.T, d deps, ctx context.Context, orderID string) {
				stubTxExec(d)

				courierID := 300
				found := &models.Delivery{
					OrderID:   orderID,
					CourierID: courierID,
				}

				expected := errors.New("delete failed")

				d.dr.
					EXPECT().
					FindDeliveryByOrderID(gomock.Any(), orderID).
					Return(found, nil)

				d.cr.
					EXPECT().
					UpdateCourier(gomock.Any(), gomock.Any()).
					Return(nil)

				d.dr.
					EXPECT().
					DeleteDelivery(gomock.Any(), orderID).
					Return(expected)
			},
			wantErr: errors.New("delete failed"),
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)

			ctx := context.Background()
			orderID := "order-1"

			c.setup(t, d, ctx, orderID)

			svc := New(d.dr, d.cr, d.txm, d.factory)

			res, err := svc.DeliveryUnassign(ctx, orderID)

			if c.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, c.wantErr.Error(), err.Error())
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			if c.check != nil {
				c.check(t, res)
			}
		})
	}
}

func TestDeliveryService_ChangeStatusCourier_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name    string
		setup   func(t *testing.T, d deps, ctx context.Context)
		want    int64
		wantErr error
	}

	cases := []tc{
		{
			name: "success",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				stubTxExec(d)

				ids := []int64{1, 2, 3}

				d.dr.
					EXPECT().
					FindExpiredBusyCouriers(gomock.Any(), gomock.Any()).
					Return(ids, nil)

				d.dr.
					EXPECT().
					SetCouriersAvailableByIDs(gomock.Any(), ids, gomock.Any()).
					Return(int64(3), nil)
			},
			want: 3,
		},
		{
			name: "error_find_expired",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				stubTxExec(d)

				expected := errors.New("db read failed")

				d.dr.
					EXPECT().
					FindExpiredBusyCouriers(gomock.Any(), gomock.Any()).
					Return(nil, expected)
			},
			wantErr: errors.New("db read failed"),
		},
		{
			name: "error_set_available",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				stubTxExec(d)

				ids := []int64{7, 8}
				expected := errors.New("db write failed")

				d.dr.
					EXPECT().
					FindExpiredBusyCouriers(gomock.Any(), gomock.Any()).
					Return(ids, nil)

				d.dr.
					EXPECT().
					SetCouriersAvailableByIDs(gomock.Any(), ids, gomock.Any()).
					Return(int64(0), expected)
			},
			wantErr: errors.New("db write failed"),
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)
			ctx := context.Background()

			c.setup(t, d, ctx)

			svc := New(d.dr, d.cr, d.txm, d.factory)

			res, err := svc.ChangeStatusCourier(ctx)

			if c.wantErr != nil {
				require.Error(t, err)
				assert.Equal(t, c.wantErr.Error(), err.Error())
				assert.Equal(t, int64(0), res)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, c.want, res)
		})
	}
}

