package dtf

import (
	"fmt"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type DeliveryTime interface {
	Deadline(now time.Time) time.Time
}

type onFoot struct{}

func (onFoot) Deadline(now time.Time) time.Time { return now.Add(30 * time.Minute) }

type scooter struct{}

func (scooter) Deadline(now time.Time) time.Time { return now.Add(15 * time.Minute) }

type car struct{}

func (car) Deadline(now time.Time) time.Time { return now.Add(5 * time.Minute) }

type DeliveryTimeFactory struct{}

func NewDeliveryTimeFactory() *DeliveryTimeFactory { return &DeliveryTimeFactory{} }

func (DeliveryTimeFactory) For(t models.TransportType) (DeliveryTime, error) {
	switch t {
	case models.TransportOnFoot:
		return onFoot{}, nil
	case models.TransportScooter:
		return scooter{}, nil
	case models.TransportCar:
		return car{}, nil
	default:
		return nil, fmt.Errorf("unknown transport type: %s", t)
	}
}
