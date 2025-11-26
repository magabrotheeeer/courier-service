package courierhandler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"

	"log/slog"
	"os"

	dtocourier "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/dto/courier"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func newLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func setChiURLParam(r *http.Request, key, val string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, val)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestCourierHandler_GetCourier_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	id := int64(123)
	model := &models.Courier{ID: int(id), Name: "Ann", Phone: "+7999", Status: models.StatusAvailable, Transport: models.TransportScooter}
	mockSvc.EXPECT().GetCourier(gomock.Any(), id).Return(model, nil)

	req := httptest.NewRequest(http.MethodGet, "/courier/123", nil)
	req = setChiURLParam(req, "id", "123")
	w := httptest.NewRecorder()

	h.GetCourier(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want %d, got %d", http.StatusOK, w.Code)
	}
	var got dtocourier.CourierResponseList
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := *dtocourier.ToCourierResponseList(*model)
	if got != want {
		t.Fatalf("mismatch: got=%v want=%v", got, want)
	}
}

func TestCourierHandler_GetCourier_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	mockSvc.EXPECT().GetCourier(gomock.Any(), int64(404)).Return(nil, errs.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/courier/404", nil)
	req = setChiURLParam(req, "id", "404")
	w := httptest.NewRecorder()

	h.GetCourier(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestCourierHandler_CreateCourier_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	body := dtocourier.CourierCreate{
		Name: "Bob", Phone: "+7", Status: "available", Transport: "scooter",
	}
	b, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		CreateCourier(gomock.Any(), dtocourier.ToDomainCreate(body)).
		Return(42, nil)

	req := httptest.NewRequest(http.MethodPost, "/courier", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.CreateCourier(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want %d, got %d", http.StatusCreated, w.Code)
	}
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["id"] != float64(42) { // json numbers are float64
		t.Fatalf("want id=42, got %v", resp["id"])
	}
}

func TestCourierHandler_CreateCourier_Conflict(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	body := dtocourier.CourierCreate{Name: "Bob", Phone: "+7", Status: "available", Transport: "scooter"}
	b, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		CreateCourier(gomock.Any(), dtocourier.ToDomainCreate(body)).
		Return(0, errs.ErrConflict)

	req := httptest.NewRequest(http.MethodPost, "/courier", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.CreateCourier(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want %d, got %d", http.StatusConflict, w.Code)
	}
}

func TestCourierHandler_CreateCourier_BadJSON(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	req := httptest.NewRequest(http.MethodPost, "/courier", bytes.NewBufferString("{bad-json"))
	w := httptest.NewRecorder()

	h.CreateCourier(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCourierHandler_UpdateCourier_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	body := dtocourier.CourierUpdate{
		ID: 7, Name: strPtr("Alice"), Phone: strPtr("+7999"),
		Status: strPtr("busy"), Transport: strPtr("car"),
	}
	b, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		UpdateCourier(gomock.Any(), dtocourier.ToCourierUpdate(body)).
		Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/courier", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.UpdateCourier(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCourierHandler_UpdateCourier_NotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	body := dtocourier.CourierUpdate{ID: 999}
	b, _ := json.Marshal(body)

	mockSvc.
		EXPECT().
		UpdateCourier(gomock.Any(), dtocourier.ToCourierUpdate(body)).
		Return(errs.ErrNotFound)

	req := httptest.NewRequest(http.MethodPut, "/courier", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.UpdateCourier(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestCourierHandler_ListCouriers_OK(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	items := []*models.Courier{
		{ID: 1, Name: "A", Status: models.StatusAvailable, Transport: models.TransportOnFoot},
		{ID: 2, Name: "B", Status: models.StatusBusy, Transport: models.TransportCar},
	}
	mockSvc.EXPECT().ListCouriers(gomock.Any()).Return(items, nil)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	w := httptest.NewRecorder()

	h.ListCouriers(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCourierHandler_ListCouriers_InternalError(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := NewMockCourierService(ctrl)
	h := NewCourierHandler(mockSvc, newLogger())

	mockSvc.EXPECT().ListCouriers(gomock.Any()).Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	w := httptest.NewRecorder()

	h.ListCouriers(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func strPtr(s string) *string { return &s }
