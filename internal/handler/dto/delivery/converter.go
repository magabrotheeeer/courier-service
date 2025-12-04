package dtodelivery

import "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"

func ToDeliveryResponseAssign(del *models.Delivery) *DeliveryResponseAssign {
	return &DeliveryResponseAssign{
		CourierID:        del.CourierID,
		OrderID:          del.OrderID,
		Transport:        string(del.Transport),
		DeliveryDeadline: del.Deadline,
	}
}

func ToDeliveryResponseUnassign(del models.Delivery) *DeliveryResponseUnassign {
	return &DeliveryResponseUnassign{
		OrderID:   del.OrderID,
		Status:    "unassigned",
		CourierID: del.CourierID,
	}
}
