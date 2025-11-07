package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	sc     CourierService
	logger *slog.Logger
}

func RegisterRoutes(h *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/ping", h.ping)
	r.Head("/healthcheck", h.healthCheck)
	r.Get("/courier/{id}", h.getCourier)
	r.Get("/couriers", h.listCouriers)
	r.Post("/courier", h.createCourier)
	r.Put("/courier", h.updateCourier)
	return r
}

func New(sc CourierService, logger *slog.Logger) *Handler {
	return &Handler{
		sc:     sc,
		logger: logger,
	}
}

func (a *Handler) getCourier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		a.logger.Warn("id is not valid", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	res, err := a.sc.GetCourier(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			a.logger.Warn("incorrect id", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			a.logger.Warn("courier is not found")
			w.WriteHeader(http.StatusNotFound)
		default:
			a.logger.Warn("internal error", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	a.logger.Info("courier is found")
	response.WriteWithData(w, http.StatusOK, *res)
}

func (a *Handler) listCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := a.sc.ListCouriers(r.Context())
	if err != nil {
		a.logger.Warn("internal error", sl.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	a.logger.Info("list couriers", "length", len(res))
	response.WriteWithData(w, http.StatusOK, res)
}

func (a *Handler) createCourier(w http.ResponseWriter, r *http.Request) {
	var req models.Courier
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Warn("bad request", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := a.sc.CreateCourier(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			a.logger.Warn("bad request", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrConflict):
			a.logger.Warn("bad request", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			a.logger.Warn("internal error", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	a.logger.Info("сourier was successfully created")
	w.WriteHeader(http.StatusCreated)
}

func (a *Handler) updateCourier(w http.ResponseWriter, r *http.Request) {
	var req models.CourierUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Warn("bad request", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := a.sc.UpdateCourier(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			a.logger.Warn("bad request", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			a.logger.Warn("courier is not found")
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, errs.ErrConflict):
			a.logger.Warn("bad request", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			a.logger.Warn("internal error", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	a.logger.Info("сourier was successfully updated")
	w.WriteHeader(http.StatusOK)
}
