package dtodelivery

import (
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func TestToDeliveryResponseAssign(t *testing.T) {
	t.Parallel()

	deadline := time.Now().UTC().Add(15 * time.Minute)

	in := &models.Delivery{
		CourierID: 7,
		OrderID:   "ord-123",
		Transport: models.TransportScooter,
		Deadline:  deadline,
	}

	got := ToDeliveryResponseAssign(in)

	if got.CourierID != in.CourierID {
		t.Fatalf("CourierID: got=%d want=%d", got.CourierID, in.CourierID)
	}
	if got.OrderID != in.OrderID {
		t.Fatalf("OrderID: got=%q want=%q", got.OrderID, in.OrderID)
	}
	if got.Transport != string(in.Transport) {
		t.Fatalf("Transport: got=%q want=%q", got.Transport, string(in.Transport))
	}
	if !got.DeliveryDeadline.Equal(in.Deadline) {
		t.Fatalf("Deadline: got=%s want=%s", got.DeliveryDeadline, in.Deadline)
	}
}

func TestToDeliveryResponseUnassign(t *testing.T) {
	t.Parallel()

	in := models.Delivery{
		CourierID: 42,
		OrderID:   "o-999",
	}

	got := ToDeliveryResponseUnassign(in)

	if got.OrderID != in.OrderID {
		t.Fatalf("OrderID: got=%q want=%q", got.OrderID, in.OrderID)
	}
	if got.CourierID != in.CourierID {
		t.Fatalf("CourierID: got=%d want=%d", got.CourierID, in.CourierID)
	}
	if got.Status != "unassigned" {
		t.Fatalf("Status: got=%q want=%q", got.Status, "unassigned")
	}
}
