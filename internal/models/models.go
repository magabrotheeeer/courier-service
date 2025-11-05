package models

type CourierStatus string

const (
	StatusAvailable CourierStatus = "available"
	StatusBusy      CourierStatus = "busy"
	StatusPaused    CourierStatus = "paused"
)

type Courier struct {
	ID     int           `json:"id,omitempty"`
	Name   string        `json:"name"`
	Phone  string        `json:"phone"`
	Status CourierStatus `json:"status"`
}
