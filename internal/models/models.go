package models

type Courier struct {
	ID     int    `json:"id,omitempty"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}
