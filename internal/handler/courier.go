package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository"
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
		a.logger.Error("id is not valid", sl.Err(err))
		response.Write(w, http.StatusBadRequest)
		return
	}
	res, err := a.sc.GetCourier(r.Context(), int64(id))
	if err == repository.ErrNotFound {
		a.logger.Error("courier is not found")
		response.Write(w, http.StatusNotFound)
		return
	}
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.Write(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("courier is found")
	response.WriteWithData(w, http.StatusOK, *res)
}

func (a *Handler) listCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := a.sc.ListCouriers(r.Context())
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.Write(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("list couriers", "length", len(res))
	response.WriteWithData(w, http.StatusOK, res)
}

func (a *Handler) createCourier(w http.ResponseWriter, r *http.Request) {
	var req models.Courier
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Error("bad request", sl.Err(err))
		response.Write(w, http.StatusBadRequest)
		return
	}
	err := a.sc.CreateCourier(r.Context(), &req)
	if err != nil {
		switch err {
		case s:
			return
		default:
			a.logger.Error("internal error", sl.Err(err))
			response.Write(w, http.StatusInternalServerError)
		}
		return
	}

	a.logger.Info("сourier was successfully created")
	response.Write(w, http.StatusCreated)
}

func (a *Handler) updateCourier(w http.ResponseWriter, r *http.Request) {
	var req models.CourierUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Error("bad request", sl.Err(err))
		response.Write(w, http.StatusBadRequest)
		return
	}
	err := a.sc.UpdateCourier(r.Context(), &req)
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.Write(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("сourier was successfully updated")
	response.Write(w, http.StatusOK)
}
