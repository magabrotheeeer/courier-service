package routeshttp

import (
	commonhttp "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/common"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/delivery"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(ch *courierhandler.CourierHandler, dh *deliveryhandler.DeliveryHandler) *chi.Mux {
	r := chi.NewRouter()

	//General
	r.Get("/ping", commonhttp.Ping)
	r.Head("/healthcheck", commonhttp.HealthCheck)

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
