package dtocourier

import "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"

func ToDomainCreate(d CourierCreate) *models.Courier {
	return &models.Courier{
		Name:      d.Name,
		Phone:     d.Phone,
		Status:    models.CourierStatus(d.Status),
		Transport: models.TransportType(d.Transport),
	}
}

func ToCourierUpdate(d CourierUpdate) *models.CourierUpdate {
	var st *models.CourierStatus
	var tr *models.TransportType
	if d.Status != nil {
		v := models.CourierStatus(*d.Status)
		st = &v
	}
	if d.Transport != nil {
		v := models.TransportType(*d.Transport)
		tr = &v
	}
	return &models.CourierUpdate{
		ID:        d.ID,
		Name:      d.Name,
		Phone:     d.Phone,
		Status:    st,
		Transport: tr,
	}
}

func ToCourierResponse(m models.Courier) *CourierResponse {
	return &CourierResponse{
		ID:        m.ID,
		Name:      m.Name,
		Phone:     m.Phone,
		Status:    string(m.Status),
	}
}

func ToCourierResponseList(m models.Courier) *CourierResponseList {
	return &CourierResponseList{
		ID:        m.ID,
		Name:      m.Name,
		Status:    string(m.Status),
		Transport: string(m.Transport),
	}
}
