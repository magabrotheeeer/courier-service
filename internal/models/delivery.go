package models

import "time"

type Delivery struct {
	ID        int
	CourierID int
	OrderID   string
	Transport TransportType
	Deadline  time.Time
}
