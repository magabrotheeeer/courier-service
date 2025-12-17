package courierhttp

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	dtocourier "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/dto/courier"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type CourierHandler struct {
	sc     courierService
	logger logger.Logger
}

func New(sc courierService, logger logger.Logger) *CourierHandler {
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
		ch.logger.Warn("get courier", sl.Err(err), slog.Int64("id", id))
		w.WriteHeader(response.MapStatus(err))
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
		ch.logger.Warn("create courier", sl.Err(err))
		w.WriteHeader(response.MapStatus(err))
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
		ch.logger.Warn("update courier", sl.Err(err))
		w.WriteHeader(response.MapStatus(err))
		return
	}

	ch.logger.Info("update courier: ok")
	w.WriteHeader(http.StatusOK)
}
