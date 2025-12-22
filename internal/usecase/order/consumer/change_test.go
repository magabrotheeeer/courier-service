package orderconsumerusecase

import (
	"context"
	"errors"
	"testing"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestOrderConsumerUsecase_Process(t *testing.T) {
	type tc struct {
		name   string
		order  models.Order
		setup  func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context)
		assert func(t *testing.T, err error)
	}

	tests := []tc{
		{
			name: "gateway GetOrderById error",
			order: models.Order{
				OrderID: "o1",
				Status:  models.OrderStatusCreated,
			},
			setup: func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context) {
				psf := NewMockprocessStatusFactory(ctrl)
				gw := NewMockgateway(ctrl)

				ctx := context.Background()
				gw.EXPECT().
					GetOrderById(gomock.Any(), "o1").
					Return(models.Order{}, errors.New("db down"))

				uc := New(psf, gw)
				return uc, ctx
			},
			assert: func(t *testing.T, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "gateway getorderbyid")
			},
		},
		{
			name: "status mismatch",
			order: models.Order{
				OrderID: "o1",
				Status:  models.OrderStatusCreated,
			},
			setup: func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context) {
				psf := NewMockprocessStatusFactory(ctrl)
				gw := NewMockgateway(ctrl)

				ctx := context.Background()
				gw.EXPECT().
					GetOrderById(gomock.Any(), "o1").
					Return(models.Order{OrderID: "o1", Status: models.OrderStatusCompleted}, nil)

				uc := New(psf, gw)
				return uc, ctx
			},
			assert: func(t *testing.T, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "status was changed")
			},
		},
		{
			name: "unknown status returns nil",
			order: models.Order{
				OrderID: "o1",
				Status:  models.OrderStatusCreated,
			},
			setup: func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context) {
				psf := NewMockprocessStatusFactory(ctrl)
				gw := NewMockgateway(ctrl)

				ctx := context.Background()
				gw.EXPECT().
					GetOrderById(gomock.Any(), "o1").
					Return(models.Order{OrderID: "o1", Status: models.OrderStatusCreated}, nil)

				psf.EXPECT().
					For(models.OrderStatusCreated).
					Return(nil)

				uc := New(psf, gw)
				return uc, ctx
			},
			assert: func(t *testing.T, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unknown order status")
			},
		},
		{
			name: "changeStatus.Process returns error",
			order: models.Order{
				OrderID: "o1",
				Status:  models.OrderStatusCreated,
			},
			setup: func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context) {
				psf := NewMockprocessStatusFactory(ctrl)
				gw := NewMockgateway(ctrl)
				cs := NewMockchangeStatus(ctrl)

				ctx := context.Background()
				gw.EXPECT().
					GetOrderById(gomock.Any(), "o1").
					Return(models.Order{OrderID: "o1", Status: models.OrderStatusCreated}, nil)

				psf.EXPECT().
					For(models.OrderStatusCreated).
					Return(cs)

				cs.EXPECT().
					Process(gomock.Any(), "o1").
					Return(errors.New("assign failed"))

				uc := New(psf, gw)
				return uc, ctx
			},
			assert: func(t *testing.T, err error) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "assign failed")
			},
		},
		{
			name: "success",
			order: models.Order{
				OrderID: "o1",
				Status:  models.OrderStatusCreated,
			},
			setup: func(ctrl *gomock.Controller) (*OrderConsumerUsecase, context.Context) {
				psf := NewMockprocessStatusFactory(ctrl)
				gw := NewMockgateway(ctrl)
				cs := NewMockchangeStatus(ctrl)

				ctx := context.Background()
				gw.EXPECT().
					GetOrderById(gomock.Any(), "o1").
					Return(models.Order{OrderID: "o1", Status: models.OrderStatusCreated}, nil)

				psf.EXPECT().
					For(models.OrderStatusCreated).
					Return(cs)

				cs.EXPECT().
					Process(gomock.Any(), "o1").
					Return(nil)

				uc := New(psf, gw)
				return uc, ctx
			},
			assert: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			uc, ctx := tt.setup(ctrl)
			err := uc.Process(ctx, tt.order)
			tt.assert(t, err)
		})
	}
}
