package deliveryhandler

import (
	"encoding/json"
	"net/http"

	dtodelivery "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/dto/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/response"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
)

type DeliveryHandler struct {
	ds     deliveryService
	logger logger.Logger
}

func New(ds deliveryService, logger logger.Logger) *DeliveryHandler {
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
		dh.logger.Warn("delivery assign", sl.Err(err))
		w.WriteHeader(response.MapStatus(err))
		return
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
		dh.logger.Warn("delivery unassign", sl.Err(err))
		w.WriteHeader(response.MapStatus(err))
		return
	}

	dh.logger.Info("unassign courier: ok")
	response.WriteData(w, http.StatusOK, dtodelivery.ToDeliveryResponseUnassign(*res))
}
