package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/utils"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/go-chi/chi/v5"
)

type Storage interface {
	GetCourier(ctx context.Context, id int64) (*models.CourierResponse, error)
	ListCouriers(ctx context.Context) ([]*models.CourierResponse, error)
	CreateCourier(ctx context.Context, model *models.CourierRequest) error
	UpdateCourier(ctx context.Context, model *models.CourierRequest) error
}

type API struct {
	storage Storage
	logger  *slog.Logger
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

func New(storage Storage, logger *slog.Logger) *API {
	return &API{
		storage: storage,
		logger:  logger,
	}
}

func (a *API) pong(w http.ResponseWriter, r *http.Request) {
	response.WriteSuccessText(w, http.StatusOK, "message", "pong")
}

func (a *API) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getCourier(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		a.logger.Error("id is not valid", sl.Err(err))
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	res, err := a.storage.GetCourier(r.Context(), int64(id))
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
	res, err := a.storage.ListCouriers(r.Context())
	if err != nil {
		a.logger.Error("internal error", sl.Err(err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	a.logger.Info("list couriers", "length:", len(res))
	response.WriteSuccessWithData(w, http.StatusOK, res)
}

func (a *API) createCourier(w http.ResponseWriter, r *http.Request) {
	var req models.CourierRequest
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
	err := a.storage.CreateCourier(r.Context(), &req)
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
	var req models.CourierRequest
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
	req.UpdatedAt = time.Now().UTC()
	err := a.storage.UpdateCourier(r.Context(), &req)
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
