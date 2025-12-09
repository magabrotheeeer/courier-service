package deliveryservice

import (
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type onFoot struct{}

func (onFoot) Deadline(now time.Time) time.Time { return now.Add(30 * time.Minute) }

type scooter struct{}

func (scooter) Deadline(now time.Time) time.Time { return now.Add(15 * time.Minute) }

type car struct{}

func (car) Deadline(now time.Time) time.Time { return now.Add(5 * time.Minute) }

type DeliveryTimeFactory struct{}

func NewFactory() *DeliveryTimeFactory { return &DeliveryTimeFactory{} }

func (DeliveryTimeFactory) For(t models.TransportType) DeliveryTime {
	switch t {
	case models.TransportOnFoot:
		return onFoot{}
	case models.TransportScooter:
		return scooter{}
	case models.TransportCar:
		return car{}
	default:
		return nil
	}
}
