package handler

import (
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/delivery"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(ch *courierhandler.CourierHandler, dh *deliveryhandler.DeliveryHandler) *chi.Mux {
	r := chi.NewRouter()

	//General
	r.Get("/ping", ping)
	r.Head("/healthcheck", healthCheck)

	//Courier
	r.Get("/courier/{id}", ch.GetCourier)
	r.Get("/couriers", ch.ListCouriers)
	r.Post("/courier", ch.CreateCourier)
	r.Put("/courier", ch.UpdateCourier)

	//Delivery
	r.Post("/delivery/assign", dh.DeliveryAssign)
	r.Post("/delivery/unassign", dh.DeliveryUnassign)
	return r
}
