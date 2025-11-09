package models

type CourierStatus string

const (
	StatusAvailable CourierStatus = "available"
	StatusBusy      CourierStatus = "busy"
	StatusPaused    CourierStatus = "paused"
)

type Courier struct {
	ID     int
	Name   string
	Phone  string
	Status CourierStatus
}

type CourierUpdate struct {
	ID     int
	Name   *string
	Phone  *string
	Status *CourierStatus
}
