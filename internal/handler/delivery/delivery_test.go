package deliveryhandler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"log/slog"
	"os"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dtodelivery "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/dto/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func newLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func decode[T any](t *testing.T, b []byte) T {
	t.Helper()
	var out T
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}

func TestDeliveryHandler_Assign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-1"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	del := &models.Delivery{
		CourierID: 5,
		OrderID:   "ord-1",
		Transport: models.TransportScooter,
		Deadline:  time.Now().Add(15 * time.Minute),
	}
	mockSvc.EXPECT().DeliveryAssign(gomock.Any(), "ord-1").Return(del, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	got := decode[dtodelivery.DeliveryResponseAssign](t, w.Body.Bytes())

	assert.Equal(t, "ord-1", got.OrderID)
	assert.Equal(t, 5, got.CourierID)
	assert.Equal(t, "scooter", got.Transport)
	assert.False(t, got.DeliveryDeadline.IsZero())
}

func TestDeliveryHandler_Assign_Conflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-1"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	mockSvc.EXPECT().DeliveryAssign(gomock.Any(), "ord-1").Return(nil, errs.ErrConflict)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestDeliveryHandler_Assign_InternalError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-err"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	mockSvc.EXPECT().DeliveryAssign(gomock.Any(), "ord-err").Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestDeliveryHandler_Assign_BadJSON(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeliveryHandler_Unassign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-2"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	del := &models.Delivery{OrderID: "ord-2", CourierID: 9}
	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-2").Return(del, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	got := decode[dtodelivery.DeliveryResponseUnassign](t, w.Body.Bytes())
	assert.Equal(t, "ord-2", got.OrderID)
	assert.Equal(t, 9, got.CourierID)
	assert.Equal(t, "unassigned", got.Status)
}

func TestDeliveryHandler_Unassign_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-404"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-404").Return(nil, errs.ErrNotFound)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeliveryHandler_Unassign_InternalError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-x"}
	b, err := json.Marshal(reqBody)
	require.NoError(t, err)

	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-x").Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
