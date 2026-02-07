package ordergrpcusecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestOrderGRPCUsecase_Process(t *testing.T) {
	t.Parallel()

	type tc struct {
		name        string
		startCursor time.Time
		orders      []models.Order
		gwErr       error
		dsResults   map[string]error
		wantErr     string
		wantCursor  time.Time
	}

	base := time.Date(2025, 1, 1, 10, 0, 0, 0, time.UTC)

	tests := []tc{
		{
			name:        "gw err",
			startCursor: base,
			gwErr:       errors.New("boom"),
			wantErr:     "get orders: fetch orders: boom",
			wantCursor:  base,
		},
		{
			name:        "no orders",
			startCursor: base,
			orders:      nil,
			wantCursor:  base,
		},
		{
			name:        "all ok",
			startCursor: base,
			orders: []models.Order{
				{OrderID: "o1", CreatedAt: base.Add(1 * time.Second)},
				{OrderID: "o2", CreatedAt: base.Add(2 * time.Second)},
			},
			dsResults:  map[string]error{"o1": nil, "o2": nil},
			wantCursor: base.Add(2*time.Second + time.Nanosecond),
		},
		{
			name:        "partial fail",
			startCursor: base,
			orders: []models.Order{
				{OrderID: "o1", CreatedAt: base.Add(1 * time.Second)},
				{OrderID: "o2", CreatedAt: base.Add(2 * time.Second)},
				{OrderID: "o3", CreatedAt: base.Add(3 * time.Second)},
			},
			dsResults:  map[string]error{"o1": nil, "o2": errors.New("fail"), "o3": nil},
			wantCursor: base.Add(3*time.Second + time.Nanosecond),
		},
		{
			name:        "all fail",
			startCursor: base,
			orders: []models.Order{
				{OrderID: "o1", CreatedAt: base.Add(10 * time.Second)},
				{OrderID: "o2", CreatedAt: base.Add(20 * time.Second)},
			},
			dsResults:  map[string]error{"o1": errors.New("fail"), "o2": errors.New("fail")},
			wantCursor: base.Add(time.Nanosecond),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			gw := NewMockgateway(ctrl)
			ds := NewMockdeliveryService(ctrl)

			uc := &OrderGRPCUsecase{gw: gw, ds: ds, cursor: tt.startCursor}

			gw.EXPECT().
				GetOrders(gomock.Any(), tt.startCursor).
				Return(tt.orders, tt.gwErr)

			if tt.gwErr == nil && len(tt.orders) > 0 {
				for _, o := range tt.orders {
					if err := tt.dsResults[o.OrderID]; err != nil {
						ds.EXPECT().
							DeliveryAssign(gomock.Any(), o.OrderID).
							Return((*models.Delivery)(nil), err)
					} else {
						ds.EXPECT().
							DeliveryAssign(gomock.Any(), o.OrderID).
							Return(&models.Delivery{}, nil)
					}
				}
			}

			err := uc.Process(context.Background())

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				require.Equal(t, tt.wantCursor, uc.cursor)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.wantCursor, uc.cursor)
		})
	}
}
