package models

import "time"

type OrderStatus string

const (
	OrderStatusCreated   OrderStatus = "created"
	OrderStatusCancelled OrderStatus = "canceled"
	OrderStatusCompleted OrderStatus = "completed"
)

type Order struct {
	OrderID   string
	CreatedAt time.Time
	Status    OrderStatus
}
