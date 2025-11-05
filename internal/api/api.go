package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/utils"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type ServiceCourier interface {
	GetCourier(ctx context.Context, id int64) (*models.Courier, error)
	ListCouriers(ctx context.Context) ([]*models.Courier, error)
	CreateCourier(ctx context.Context, model *models.Courier) error
	UpdateCourier(ctx context.Context, model *models.Courier) error
}

type API struct {
	sc     ServiceCourier
	logger *slog.Logger
}

func (a *API) RegisterRoutes() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/ping", a.pong)
	r.Head("/healthcheck", a.healthCheck)
	r.Get("/courier/{id}", a.getCourier)
	r.Get("/couriers", a.listCouriers)
	r.Post("/courier", a.createCourier)
	r.Put("/courier", a.updateCourier)
	return r
}

func New(sc ServiceCourier, logger *slog.Logger) *API {
	return &API{
		sc:     sc,
		logger: logger,
	}
}

func (a *API) pong(w http.ResponseWriter, r *http.Request) {
	response.WriteSuccessText(w, http.StatusOK, "message", "pong")
}

func (a *API) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getCourier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		a.logger.Error("id is not valid", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if id <= 0 {
		a.logger.Error("id must be positive", slog.Int64("id", id))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	res, err := a.sc.GetCourier(r.Context(), int64(id))
	if err == storage.ErrNotFound {
		a.logger.Error("courier is not found")
		response.WriteError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}
	
	a.logger.Info("courier is found")
	response.WriteSuccessWithData(w, http.StatusOK, *res)
}

func (a *API) listCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := a.sc.ListCouriers(r.Context())
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("list couriers", "length", len(res))
	response.WriteSuccessWithData(w, http.StatusOK, res)
}

func (a *API) createCourier(w http.ResponseWriter, r *http.Request) {
	var req models.Courier
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Error("bad request", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if err := utils.ValidateModelCourier(&req); err != nil {
		a.logger.Error("validation error", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	err := a.sc.CreateCourier(r.Context(), &req)
	if err == storage.ErrConflict {
		a.logger.Error("courier with that number is exist")
		response.WriteError(w, http.StatusConflict)
		return
	}
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("сourier was successfully created")
	response.WriteSuccess(w, http.StatusCreated)
}

func (a *API) updateCourier(w http.ResponseWriter, r *http.Request) {
	var req models.Courier
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.logger.Error("bad request", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if err := utils.ValidateModelCourier(&req); err != nil {
		a.logger.Error("validation error", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if req.ID <= 0 {
		a.logger.Error("id is required and must be positive")
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	err := a.sc.UpdateCourier(r.Context(), &req)
	if err == storage.ErrNotFound {
		a.logger.Error("courier is not found")
		response.WriteError(w, http.StatusNotFound)
		return
	}
	if err == storage.ErrConflict {
		a.logger.Error("courier with that number is exist")
		response.WriteError(w, http.StatusConflict)
		return
	}
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}
	
	a.logger.Info("сourier was successfully updated")
	response.WriteSuccess(w, http.StatusOK)
}
