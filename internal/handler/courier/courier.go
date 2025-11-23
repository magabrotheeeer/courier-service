package courierhandler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	dtocourier "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/dto/courier"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type CourierHandler struct {
	sc     courierService
	logger *slog.Logger
}

func NewCourierHandler(sc courierService, logger *slog.Logger) *CourierHandler {
	return &CourierHandler{sc: sc, logger: logger}
}

func (ch *CourierHandler) GetCourier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ch.logger.Warn("parse id", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := ch.sc.GetCourier(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			ch.logger.Warn("get courier: invalid input", sl.Err(err), slog.Int64("id", id))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			ch.logger.Warn("get courier: not found", slog.Int64("id", id))
			w.WriteHeader(http.StatusNotFound)
		default:
			ch.logger.Warn("get courier", sl.Err(err), slog.Int64("id", id))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	ch.logger.Info("get courier: ok", slog.Int64("id", id))
	response.WriteData(w, http.StatusOK, dtocourier.ToCourierResponseList(*res))
}

func (ch *CourierHandler) ListCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := ch.sc.ListCouriers(r.Context())
	if err != nil {
		ch.logger.Warn("list couriers", sl.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	out := make([]dtocourier.CourierResponseList, 0, len(res))
	for _, m := range res {
		out = append(out, *dtocourier.ToCourierResponseList(*m))
	}

	ch.logger.Info("list couriers: ok", slog.Int("count", len(out)))
	response.WriteData(w, http.StatusOK, out)
}

func (ch *CourierHandler) CreateCourier(w http.ResponseWriter, r *http.Request) {
	var req dtocourier.CourierCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ch.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := ch.sc.CreateCourier(r.Context(), dtocourier.ToDomainCreate(req))
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			ch.logger.Warn("create courier: invalid input", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrConflict):
			ch.logger.Warn("create courier: conflict", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			ch.logger.Warn("create courier", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	ch.logger.Info("create courier: ok", slog.Any("id", id))
	response.WriteText(w, http.StatusCreated, "id", id)
}

func (ch *CourierHandler) UpdateCourier(w http.ResponseWriter, r *http.Request) {
	var req dtocourier.CourierUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ch.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := ch.sc.UpdateCourier(r.Context(), dtocourier.ToCourierUpdate(req)); err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			ch.logger.Warn("update courier: invalid input", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			ch.logger.Warn("update courier: not found")
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, errs.ErrConflict):
			ch.logger.Warn("update courier: conflict", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			ch.logger.Warn("update courier", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	ch.logger.Info("update courier: ok")
	w.WriteHeader(http.StatusOK)
}
