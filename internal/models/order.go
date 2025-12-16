package models

import "time"

type OrderStatus string

const (
	StatusCreated   OrderStatus = "created"
	StatusCancelled OrderStatus = "cancelled"
	StatusCompleted OrderStatus = "completed"
)

type Order struct {
	ID        string
	CreatedAt time.Time
	Status    OrderStatus
}
