package deliveryhandler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	dtodelivery "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/dto/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
)

type DeliveryHandler struct {
	ds     deliveryService
	logger *slog.Logger
}

func NewDeliveryHandler(ds deliveryService, logger *slog.Logger) *DeliveryHandler {
	return &DeliveryHandler{ds: ds, logger: logger}
}

func (dh *DeliveryHandler) DeliveryAssign(w http.ResponseWriter, r *http.Request) {
	var req dtodelivery.DeliveryRequst
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dh.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	res, err := dh.ds.DeliveryAssign(r.Context(), req.OrderID)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrConflict):
			dh.logger.Warn("delivery assign: all couriers are busy", sl.Err(err))
			w.WriteHeader(http.StatusConflict)
			return
		default:
			dh.logger.Warn("delivery assign: internal error", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	dh.logger.Info("assign courier: ok")
	response.WriteData(w, http.StatusOK, dtodelivery.ToDeliveryResponseAssign(res))
}

func (dh *DeliveryHandler) DeliveryUnassign(w http.ResponseWriter, r *http.Request) {
	var req dtodelivery.DeliveryRequst
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		dh.logger.Warn("decode body", sl.Err(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	res, err := dh.ds.DeliveryUnassign(r.Context(), req.OrderID)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrNotFound):
			dh.logger.Warn("delivery unassign: relation courier and delivery not found", sl.Err(err))
			w.WriteHeader(http.StatusNotFound)
			return
		default:
			dh.logger.Warn("delivery unassign: internal error", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}
	dh.logger.Info("unassign courier: ok")
	response.WriteData(w, http.StatusOK, dtodelivery.ToDeliveryResponseUnassign(*res))

}
