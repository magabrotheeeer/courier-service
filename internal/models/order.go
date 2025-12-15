package models

import "time"

type Order struct {
	ID                string
	UserID            string
	OrderNumber       string
	FIO               string
	RestarauntID      string
	Items             []*Item
	Address           *DeliveryAddress
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	EstimatedDelivery time.Time
}

type Item struct {
	Name       string
	Price      int
	Quantity   int
	TotalPrice int
}

type DeliveryAddress struct {
	Street    string
	House     string
	Apartment string
	Floor     string
	Comment   string
}
