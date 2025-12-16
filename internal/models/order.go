package models

import "time"

type Order struct {
	ID        string
	CreatedAt time.Time
}
