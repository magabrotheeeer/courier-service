package courierhttp

import (
	"encoding/json"
	"net/http"
	"strconv"

	dtocourier "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/dto/courier"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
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
		ch.logger.Warn("parse id", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := ch.sc.GetCourier(r.Context(), id)
	if err != nil {
		ch.logger.Warn("get courier", "error", err, "id", id)
		w.WriteHeader(response.MapStatus(err))
		return
	}

	ch.logger.Info("get courier: ok", "id", id)
	if err = response.WriteData(w, http.StatusOK, dtocourier.ToCourierResponseList(*res)); err != nil {
		ch.logger.Warn("error", err)
	}
}

func (ch *CourierHandler) ListCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := ch.sc.ListCouriers(r.Context())
	if err != nil {
		ch.logger.Warn("list couriers", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	out := make([]dtocourier.CourierResponseList, 0, len(res))
	for _, m := range res {
		out = append(out, *dtocourier.ToCourierResponseList(*m))
	}

	ch.logger.Info("list couriers: ok", "count", len(out))
	if err = response.WriteData(w, http.StatusOK, out); err != nil {
		ch.logger.Warn("error", err)
	}
}

func (ch *CourierHandler) CreateCourier(w http.ResponseWriter, r *http.Request) {
	var req dtocourier.CourierCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ch.logger.Warn("decode body", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := ch.sc.CreateCourier(r.Context(), dtocourier.ToDomainCreate(req))
	if err != nil {
		ch.logger.Warn("create courier", "error", err)
		w.WriteHeader(response.MapStatus(err))
		return
	}

	ch.logger.Info("create courier: ok", "id", id)
	if err = response.WriteText(w, http.StatusCreated, "id", id); err != nil {
		ch.logger.Warn("err", err)
	}
}

func (ch *CourierHandler) UpdateCourier(w http.ResponseWriter, r *http.Request) {
	var req dtocourier.CourierUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ch.logger.Warn("decode body", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := ch.sc.UpdateCourier(r.Context(), dtocourier.ToCourierUpdate(req)); err != nil {
		ch.logger.Warn("update courier", "error", err)
		w.WriteHeader(response.MapStatus(err))
		return
	}

	ch.logger.Info("update courier: ok")
	w.WriteHeader(http.StatusOK)
}
