package dtoorder

import "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"

func ToDomainOrder(o OrderRequest) *models.Order {
	return &models.Order{
		OrderID:   o.OrderID,
		Status:    models.OrderStatus(o.Status),
		CreatedAt: o.CreatedAt,
	}
}
