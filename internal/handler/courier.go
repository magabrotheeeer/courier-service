package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	sc     courierService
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

func New(sc courierService, logger *slog.Logger) *Handler {
	return &Handler{sc: sc, logger: logger}
}

func (h *Handler) getCourier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.logger.Warn("parse id", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := h.sc.GetCourier(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			h.logger.Warn("get courier: invalid input", sl.Err(err), slog.Int64("id", id))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			h.logger.Warn("get courier: not found", slog.Int64("id", id))
			w.WriteHeader(http.StatusNotFound)
		default:
			h.logger.Error("get courier", sl.Err(err), slog.Int64("id", id))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	h.logger.Info("get courier: ok", slog.Int64("id", id))
	response.WriteWithData(w, http.StatusOK, toDTO(*res))
}

func (h *Handler) listCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := h.sc.ListCouriers(r.Context())
	if err != nil {
		h.logger.Error("list couriers", sl.Err(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	out := make([]CourierResponseDTO, 0, len(res))
	for _, m := range res {
		out = append(out, *toDTO(*m))
	}

	h.logger.Info("list couriers: ok", slog.Int("count", len(out)))
	response.WriteWithData(w, http.StatusOK, out)
}

func (h *Handler) createCourier(w http.ResponseWriter, r *http.Request) {
	var req CourierCreateDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := h.sc.CreateCourier(r.Context(), toDomainCreate(req))
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			h.logger.Warn("create courier: invalid input", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrConflict):
			h.logger.Warn("create courier: conflict", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			h.logger.Error("create courier", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	h.logger.Info("create courier: ok", slog.Any("id", id))
	response.WriteWithText(w, http.StatusCreated, "id", id)
}

func (h *Handler) updateCourier(w http.ResponseWriter, r *http.Request) {
	var req CourierUpdateDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.sc.UpdateCourier(r.Context(), toDomainUpdate(req)); err != nil {
		switch {
		case errors.Is(err, errs.ErrInvalid):
			h.logger.Warn("update courier: invalid input", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
		case errors.Is(err, errs.ErrNotFound):
			h.logger.Warn("update courier: not found")
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, errs.ErrConflict):
			h.logger.Warn("update courier: conflict", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
		default:
			h.logger.Error("update courier", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	h.logger.Info("update courier: ok")
	w.WriteHeader(http.StatusOK)
}
