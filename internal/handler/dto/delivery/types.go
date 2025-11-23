package dtodelivery

import "time"

type DeliveryRequst struct {
	OrderID string `json:"order_id"`
}

type DeliveryResponseAssign struct {
	CourierID        int64       `json:"courier_id"`
	OrderID          string    `json:"order_id"`
	Transport        string    `json:"transport_type"`
	DeliveryDeadline time.Time `json:"delivery_deadline"`
}

type DeliveryResponseUnassign struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CourierID int64    `json:"courier_id"`
}
