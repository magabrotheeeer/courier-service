package models

import "time"

type Delivery struct {
	ID        int
	CourierID int64
	OrderID   string
	Transport TransportType
	Deadline  time.Time
}
