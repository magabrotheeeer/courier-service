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

	dtodelivery "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/dto/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/golang/mock/gomock"
)

func newLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestDeliveryHandler_Assign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-1"}
	b, _ := json.Marshal(reqBody)

	del := &models.Delivery{
		CourierID: 5, OrderID: "ord-1", Transport: models.TransportScooter,
		Deadline: time.Now().Add(15), 
	}
	mockSvc.EXPECT().DeliveryAssign(gomock.Any(), "ord-1").Return(del, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want %d, got %d", http.StatusOK, w.Code)
	}
	var got dtodelivery.DeliveryResponseAssign
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.OrderID != "ord-1" || got.CourierID != 5 || got.Transport != "scooter" {
		t.Fatalf("bad response: %+v", got)
	}
}

func TestDeliveryHandler_Assign_Conflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-1"}
	b, _ := json.Marshal(reqBody)

	mockSvc.EXPECT().DeliveryAssign(gomock.Any(), "ord-1").Return(nil, errs.ErrConflict)

	req := httptest.NewRequest(http.MethodPost, "/delivery/assign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryAssign(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want %d, got %d", http.StatusConflict, w.Code)
	}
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
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestDeliveryHandler_Unassign_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-2"}
	b, _ := json.Marshal(reqBody)

	del := &models.Delivery{OrderID: "ord-2", CourierID: 9}
	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-2").Return(del, nil)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want %d, got %d", http.StatusOK, w.Code)
	}
	var got dtodelivery.DeliveryResponseUnassign
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.OrderID != "ord-2" || got.CourierID != 9 || got.Status != "unassigned" {
		t.Fatalf("bad response: %+v", got)
	}
}

func TestDeliveryHandler_Unassign_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-404"}
	b, _ := json.Marshal(reqBody)

	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-404").Return(nil, errs.ErrNotFound)

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestDeliveryHandler_Unassign_InternalError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockDeliveryService(ctrl)
	h := NewDeliveryHandler(mockSvc, newLogger())

	reqBody := dtodelivery.DeliveryRequst{OrderID: "ord-x"}
	b, _ := json.Marshal(reqBody)

	mockSvc.EXPECT().DeliveryUnassign(gomock.Any(), "ord-x").Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.DeliveryUnassign(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want %d, got %d", http.StatusInternalServerError, w.Code)
	}
}
