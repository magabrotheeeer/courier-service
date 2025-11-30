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

type fakeTx struct{}

func (fakeTx) Do(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

func newCtrl(t *testing.T) *gomock.Controller {
	t.Helper()
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	return ctrl
}

func TestService_GetCourier(t *testing.T) {
	t.Parallel()

	t.Run("invalid id -> error, repo not called", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		_, err := svc.GetCourier(context.Background(), 0)
		require.Error(t, err)
	})

	t.Run("ok -> returns model from repo", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		want := &models.Courier{ID: 10, Name: "John"}
		mockRepo.EXPECT().GetCourier(gomock.Any(), int64(10)).Return(want, nil)

		got, err := svc.GetCourier(context.Background(), 10)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, 10, got.ID)
		assert.Equal(t, "John", got.Name)
	})
}

func TestService_ListCouriers(t *testing.T) {
	t.Parallel()

	ctrl := newCtrl(t)
	mockRepo := NewMockCourierRepository(ctrl)
	svc := NewCourierService(mockRepo, fakeTx{})

	mockRepo.EXPECT().ListCouriers(gomock.Any()).
		Return([]*models.Courier{{ID: 1}, {ID: 2}}, nil)

	res, err := svc.ListCouriers(context.Background())
	require.NoError(t, err)
	require.Len(t, res, 2)
}

func TestService_CreateCourier(t *testing.T) {
	t.Parallel()

	t.Run("invalid model -> error, repo not called", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		in := &models.Courier{
			Name:      "Mike",
			Phone:     "123",
			Status:    models.StatusAvailable,
			Transport: models.TransportCar,
		}
		_, err := svc.CreateCourier(context.Background(), in)
		require.Error(t, err)
	})

	t.Run("ok -> repo.CreateCourier called, returns id", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		in := &models.Courier{
			Name:      "Mike",
			Phone:     "+79991234567",
			Status:    models.StatusAvailable,
			Transport: models.TransportOnFoot,
		}
		mockRepo.EXPECT().CreateCourier(gomock.Any(), in).Return(42, nil)

		id, err := svc.CreateCourier(context.Background(), in)
		require.NoError(t, err)
		assert.Equal(t, 42, id)
	})

	t.Run("repo error bubbles up", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		in := &models.Courier{
			Name:      "Mike",
			Phone:     "+79991234567",
			Status:    models.StatusAvailable,
			Transport: models.TransportCar,
		}
		mockRepo.EXPECT().CreateCourier(gomock.Any(), in).Return(0, errors.New("db"))

		_, err := svc.CreateCourier(context.Background(), in)
		require.Error(t, err)
	})
}

func TestService_UpdateCourier(t *testing.T) {
	t.Parallel()

	t.Run("invalid update -> error, repo not called", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		in := &models.CourierUpdate{ID: 0}
		err := svc.UpdateCourier(context.Background(), in)
		require.Error(t, err)
	})

	t.Run("ok -> repo.UpdateCourier called", func(t *testing.T) {
		t.Parallel()

		ctrl := newCtrl(t)
		mockRepo := NewMockCourierRepository(ctrl)
		svc := NewCourierService(mockRepo, fakeTx{})

		name := "New Name"
		in := &models.CourierUpdate{ID: 10, Name: &name}

		mockRepo.EXPECT().UpdateCourier(gomock.Any(), in).Return(nil)

		err := svc.UpdateCourier(context.Background(), in)
		require.NoError(t, err)
	})
}
