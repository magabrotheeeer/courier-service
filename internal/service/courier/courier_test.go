
package courierservice

import (
	"context"
	"errors"
	"testing"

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
	cr  *MockcourierRepository
	txm *Mocktx
}

func makeDeps(t *testing.T) deps {
	t.Helper()
	ctrl := newCtrl(t)

	return deps{
		cr:  NewMockcourierRepository(ctrl),
		txm: NewMocktx(ctrl),
	}
}


func TestCourierService_GetCourier_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name    string
		id      int64
		setup   func(t *testing.T, d deps, ctx context.Context, id int64)
		want    *models.Courier
		wantErr bool
	}

	cases := []tc{
		{
			name: "success",
			id:   10,
			setup: func(t *testing.T, d deps, ctx context.Context, id int64) {
				c := &models.Courier{
					ID:     10,
					Status: models.StatusAvailable,
				}
				d.cr.
					EXPECT().
					GetCourier(ctx, id).
					Return(c, nil)
			},
			want:    &models.Courier{ID: 10, Status: models.StatusAvailable},
			wantErr: false,
		},
		{
			name: "repo_error",
			id:   11,
			setup: func(t *testing.T, d deps, ctx context.Context, id int64) {
				expected := errors.New("db error")
				d.cr.
					EXPECT().
					GetCourier(ctx, id).
					Return(nil, expected)
			},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid_id",
			id:      0,
			setup:   nil,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid_negative_id",
			id:      -1,
			setup:   nil,
			want:    nil,
			wantErr: true,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)
			ctx := context.Background()

			if c.setup != nil {
				c.setup(t, d, ctx, c.id)
			}

			svc := New(d.cr, d.txm)

			res, err := svc.GetCourier(ctx, c.id)

			if c.wantErr {
				require.Error(t, err)
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, res)

			assert.Equal(t, c.want.ID, res.ID)
			assert.Equal(t, c.want.Status, res.Status)
		})
	}
}

func TestCourierService_ListCouriers_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name  string
		setup func(t *testing.T, d deps, ctx context.Context)
		want  []*models.Courier
		err   bool
	}

	cases := []tc{
		{
			name: "success_empty",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				d.cr.
					EXPECT().
					ListCouriers(ctx).
					Return([]*models.Courier{}, nil)
			},
			want: []*models.Courier{},
			err:  false,
		},
		{
			name: "success_non_empty",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				list := []*models.Courier{
					{ID: 1, Status: models.StatusAvailable},
					{ID: 2, Status: models.StatusBusy},
				}
				d.cr.
					EXPECT().
					ListCouriers(ctx).
					Return(list, nil)
			},
			want: []*models.Courier{
				{ID: 1, Status: models.StatusAvailable},
				{ID: 2, Status: models.StatusBusy},
			},
			err: false,
		},
		{
			name: "repo_error",
			setup: func(t *testing.T, d deps, ctx context.Context) {
				d.cr.
					EXPECT().
					ListCouriers(ctx).
					Return(nil, errors.New("db error"))
			},
			want: nil,
			err:  true,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)
			ctx := context.Background()

			c.setup(t, d, ctx)

			svc := New(d.cr, d.txm)

			res, err := svc.ListCouriers(ctx)

			if c.err {
				require.Error(t, err)
				assert.Nil(t, res)
				return
			}

			require.NoError(t, err)
			assert.Len(t, res, len(c.want))

			for i := range c.want {
				assert.Equal(t, c.want[i].ID, res[i].ID)
				assert.Equal(t, c.want[i].Status, res[i].Status)
			}
		})
	}
}



func TestCourierService_CreateCourier_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name      string
		model     *models.Courier
		setup     func(t *testing.T, d deps, ctx context.Context, model *models.Courier)
		wantID    int
		wantErr   bool
		wantPanic bool
	}

	validCourier := func(transport models.TransportType) *models.Courier {
		return &models.Courier{
			Name:      "Ivan Petrov",
			Phone:     "+79990000000",
			Status:    models.StatusAvailable,
			Transport: transport,
		}
	}

	cases := []tc{
		{
			name:  "success",
			model: validCourier(models.TransportOnFoot),
			setup: func(t *testing.T, d deps, ctx context.Context, model *models.Courier) {
				d.cr.
					EXPECT().
					CreateCourier(ctx, model).
					Return(123, nil)
			},
			wantID:  123,
			wantErr: false,
		},
		{
			name:  "repo_error",
			model: validCourier(models.TransportScooter),
			setup: func(t *testing.T, d deps, ctx context.Context, model *models.Courier) {
				d.cr.
					EXPECT().
					CreateCourier(ctx, model).
					Return(0, errors.New("insert failed"))
			},
			wantID:  0,
			wantErr: true,
		},
		{
			name:      "invalid_model_nil",
			model:     nil,
			setup:     nil,
			wantPanic: true,
		},
		{
			name: "invalid_model_fields_blank_name",
			model: &models.Courier{
				Name:      "",
				Phone:     "+79990000000",
				Status:    models.StatusAvailable,
				Transport: models.TransportOnFoot,
			},
			setup:   nil,
			wantErr: true,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)
			ctx := context.Background()

			if c.setup != nil {
				c.setup(t, d, ctx, c.model)
			}

			svc := New(d.cr, d.txm)

			call := func() (int, error) {
				return svc.CreateCourier(ctx, c.model)
			}

			if c.wantPanic {
				assert.Panics(t, func() { _, _ = call() })
				return
			}

			id, err := call()

			if c.wantErr {
				require.Error(t, err)
				assert.Equal(t, 0, id)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, c.wantID, id)
		})
	}
}




func TestCourierService_UpdateCourier_Table(t *testing.T) {
	t.Parallel()

	type tc struct {
		name      string
		model     *models.CourierUpdate
		setup     func(t *testing.T, d deps, ctx context.Context, model *models.CourierUpdate)
		wantErr   bool
		wantPanic bool
	}

	statusBusy := models.StatusBusy

	cases := []tc{
		{
			name: "success",
			model: &models.CourierUpdate{
				ID:     10,
				Status: &statusBusy,
			},
			setup: func(t *testing.T, d deps, ctx context.Context, model *models.CourierUpdate) {
				d.cr.
					EXPECT().
					UpdateCourier(ctx, model).
					Return(nil)
			},
			wantErr: false,
		},
		{
			name: "repo_error",
			model: &models.CourierUpdate{
				ID:     11,
				Status: &statusBusy,
			},
			setup: func(t *testing.T, d deps, ctx context.Context, model *models.CourierUpdate) {
				d.cr.
					EXPECT().
					UpdateCourier(ctx, model).
					Return(errors.New("update failed"))
			},
			wantErr: true,
		},
		{
			name:      "invalid_model_nil",
			model:     nil,
			setup:     nil,
			wantPanic: true,
		},
		{
			name: "invalid_model_fields",
			model: &models.CourierUpdate{
				ID: 0,
			},
			setup:   nil,
			wantErr: true,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			d := makeDeps(t)
			ctx := context.Background()

			if c.setup != nil {
				c.setup(t, d, ctx, c.model)
			}

			svc := New(d.cr, d.txm)

			call := func() error {
				return svc.UpdateCourier(ctx, c.model)
			}

			if c.wantPanic {
				assert.Panics(t, func() { _ = call() })
				return
			}

			err := call()

			if c.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}

