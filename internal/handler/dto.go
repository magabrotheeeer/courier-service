package handler

import "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"

type CourierCreateDTO struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}

type CourierUpdateDTO struct {
	ID     int     `json:"id"`
	Name   *string `json:"name,omitempty"`
	Phone  *string `json:"phone,omitempty"`
	Status *string `json:"status,omitempty"`
}

type CourierResponseDTO struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}

func toDomainCreate(d CourierCreateDTO) *models.Courier {
	return &models.Courier{
		Name:   d.Name,
		Phone:  d.Phone,
		Status: models.CourierStatus(d.Status),
	}
}

func toDomainUpdate(d CourierUpdateDTO) *models.CourierUpdate {
	var st *models.CourierStatus
	if d.Status != nil {
		v := models.CourierStatus(*d.Status)
		st = &v
	}
	return &models.CourierUpdate{
		ID:     d.ID,
		Name:   d.Name,
		Phone:  d.Phone,
		Status: st,
	}
}

func toDTO(m models.Courier) *CourierResponseDTO {
	return &CourierResponseDTO{
		ID:     m.ID,
		Name:   m.Name,
		Phone:  m.Phone,
		Status: string(m.Status),
	}
}
