package models

type CourierStatus string

const (
	StatusAvailable CourierStatus = "available"
	StatusBusy      CourierStatus = "busy"
	StatusPaused    CourierStatus = "paused"
)

type TransportType string

const (
	TransportOnFoot  TransportType = "on_foot"
	TransportScooter TransportType = "scooter"
	TransportCar     TransportType = "car"
)

type Courier struct {
	ID        int64
	Name      string
	Phone     string
	Status    CourierStatus
	Transport TransportType
}

type CourierGet struct {
	ID     int64
	Name   string
	Phone  string
	Status CourierStatus
}

type CourierUpdate struct {
	ID        int64
	Name      *string
	Phone     *string
	Status    *CourierStatus
	Transport *TransportType
}
