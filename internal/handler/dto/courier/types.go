package dtocourier

type CourierCreate struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Status    string `json:"status"`
	Transport string `json:"transport_type"`
}

type CourierUpdate struct {
	ID        int64   `json:"id"`
	Name      *string `json:"name,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Status    *string `json:"status,omitempty"`
	Transport *string `json:"transport_type,omitempty"`
}

type CourierResponse struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}

type CourierResponseList struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Transport string `json:"transport_type"`
}
