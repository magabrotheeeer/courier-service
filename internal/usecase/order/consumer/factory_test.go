package orderconsumerusecase

import (
	"context"
	"errors"
	"testing"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestProcessStatusFactory_For(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ds := NewMockdeliveryService(ctrl)
	f := NewFactory(ds)

	tests := []struct {
		name    string
		status  models.OrderStatus
		wantNil bool
	}{
		{"created -> handler exists", models.OrderStatusCreated, false},
		{"cancelled -> handler exists", models.OrderStatusCancelled, false},
		{"completed -> handler exists", models.OrderStatusCompleted, false},
		{"unknown -> nil", models.OrderStatus("pending"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := f.For(tt.status)
			if tt.wantNil {
				require.Nil(t, h)
				return
			}
			require.NotNil(t, h)
		})
	}
}

func TestChangeStatusHandlers_Process(t *testing.T) {
	type tc struct {
		name    string
		status  models.OrderStatus
		setup   func(ds *MockdeliveryService)
		wantErr bool
	}

	tests := []tc{
		{
			name:   "created DeliveryAssign success",
			status: models.OrderStatusCreated,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryAssign(gomock.Any(), "o1").
					Return(&models.Delivery{}, nil)
			},
			wantErr: false,
		},
		{
			name:   "created DeliveryAssign error",
			status: models.OrderStatusCreated,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryAssign(gomock.Any(), "o1").
					Return(nil, errors.New("assign fail"))
			},
			wantErr: true,
		},
		{
			name:   "cancelled DeliveryUnassign success",
			status: models.OrderStatusCancelled,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryUnassign(gomock.Any(), "o1").
					Return(&models.Delivery{}, nil)
			},
			wantErr: false,
		},
		{
			name:   "cancelled DeliveryUnassign error",
			status: models.OrderStatusCancelled,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryUnassign(gomock.Any(), "o1").
					Return(nil, errors.New("unassign fail"))
			},
			wantErr: true,
		},
		{
			name:   "completed DeliveryComplete success",
			status: models.OrderStatusCompleted,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryComplete(gomock.Any(), "o1").
					Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "completed DeliveryComplete error",
			status: models.OrderStatusCompleted,
			setup: func(ds *MockdeliveryService) {
				ds.EXPECT().
					DeliveryComplete(gomock.Any(), "o1").
					Return(errors.New("complete fail"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			ds := NewMockdeliveryService(ctrl)
			f := NewFactory(ds)

			h := f.For(tt.status)
			require.NotNil(t, h, "factory must return handler for known status")

			tt.setup(ds)

			err := h.Process(context.Background(), "o1")
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
