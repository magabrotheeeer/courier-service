package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api/utils"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type Storage interface {
	FindCourierByID(ctx context.Context, id int64) error
	GetCourier(ctx context.Context, id int64) (*models.CourierResp, error)
	ListCouriers(ctx context.Context) ([]*models.CourierResp, error)
	CreateCourier(ctx context.Context, model *models.CourierReq) error
	UpdateCourier(ctx context.Context, model *models.CourierReq) error
}

type API struct {
	storage Storage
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

func New(storage Storage) *API {
	return &API{storage: storage}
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
		zap.L().Error("id is not valid")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	err = a.storage.FindCourierByID(r.Context(), int64(id))
	if err == storage.ErrNotFound {
		zap.L().Error("courier is not found")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		zap.L().Error(err.Error())
		response.WriteError(w, http.StatusInternalServerError)
		return
	}
	res, err := a.storage.GetCourier(r.Context(), int64(id))
	if err != nil {
		zap.L().Error(err.Error())
		response.WriteError(w, http.StatusInternalServerError)
		return
	}
	zap.L().Info("courier is found")
	response.WriteSuccessWithData(w, http.StatusOK, *res)
}

func (a *API) listCouriers(w http.ResponseWriter, r *http.Request) {
	res, err := a.storage.ListCouriers(r.Context())
	if err != nil {
		zap.L().Error("courier with that number is exist")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	zap.L().Info("list couriers",
		zap.Any("list:", res),
	)
	response.WriteSuccessWithData(w, http.StatusOK, res)
}

func (a *API) createCourier(w http.ResponseWriter, r *http.Request) {
	var req models.CourierReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		zap.L().Error("bad request")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if !utils.ValidateModelCourier(&req) {
		zap.L().Error("bad request")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	err := a.storage.CreateCourier(r.Context(), &req)
	if err == storage.ErrConflict {
		zap.L().Error("courier with that number is exist")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusConflict)
		return
	}
	if err != nil {
		zap.L().Error(err.Error())
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	zap.L().Info("сourier was successfully created")
	response.WriteSuccess(w, http.StatusCreated)

}

func (a *API) updateCourier(w http.ResponseWriter, r *http.Request) {
	var req models.CourierReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		zap.L().Error("bad request")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	if !utils.ValidateModelCourier(&req) {
		zap.L().Error("bad request")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusBadRequest)
		return
	}
	err := a.storage.FindCourierByID(r.Context(), int64(req.ID))
	if err == storage.ErrNotFound {
		zap.L().Error("courier is not found")
		//не было указано, что нужно выводить текст ошибки пользователю
		response.WriteError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		zap.L().Error(err.Error())
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	req.UpdatedAt = time.Now()
	a.storage.UpdateCourier(r.Context(), &req)
	zap.L().Info("сourier was successfully updated")
	response.WriteSuccess(w, http.StatusOK)
}
