package dtocourier

import (
	"testing"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func TestToDomainCreate(t *testing.T) {
	t.Parallel()

	in := CourierCreate{
		Name:      "Mike",
		Phone:     "+79991234567",
		Status:    "available",
		Transport: "car",
	}
	got := ToDomainCreate(in)

	if got.Name != in.Name {
		t.Fatalf("Name: got=%q want=%q", got.Name, in.Name)
	}
	if got.Phone != in.Phone {
		t.Fatalf("Phone: got=%q want=%q", got.Phone, in.Phone)
	}
	if got.Status != models.CourierStatus(in.Status) {
		t.Fatalf("Status: got=%q want=%q", got.Status, models.CourierStatus(in.Status))
	}
	if got.Transport != models.TransportType(in.Transport) {
		t.Fatalf("Transport: got=%q want=%q", got.Transport, models.TransportType(in.Transport))
	}
}

func TestToCourierUpdate_NilStatusAndTransport(t *testing.T) {
	t.Parallel()

	name := "John"
	phone := "+79990000000"
	in := CourierUpdate{
		ID:     42,
		Name:   &name,
		Phone:  &phone,
		Status: nil,
		Transport: nil,
	}

	got := ToCourierUpdate(in)

	if got.ID != in.ID {
		t.Fatalf("ID: got=%d want=%d", got.ID, in.ID)
	}
	if got.Name == nil || *got.Name != name {
		t.Fatalf("Name: got=%v want=%q", got.Name, name)
	}
	if got.Phone == nil || *got.Phone != phone {
		t.Fatalf("Phone: got=%v want=%q", got.Phone, phone)
	}
	if got.Status != nil {
		t.Fatalf("Status: expected nil, got=%v", got.Status)
	}
	if got.Transport != nil {
		t.Fatalf("Transport: expected nil, got=%v", got.Transport)
	}
}

func TestToCourierUpdate_AllFields(t *testing.T) {
	t.Parallel()

	var (
		name      = "Alice"
		phone     = "+79991112233"
		statusStr = "busy"
		trStr     = "scooter"
	)
	in := CourierUpdate{
		ID:        7,
		Name:      &name,
		Phone:     &phone,
		Status:    &statusStr,
		Transport: &trStr,
	}

	got := ToCourierUpdate(in)

	if got.ID != 7 {
		t.Fatalf("ID: got=%d want=7", got.ID)
	}
	if got.Name == nil || *got.Name != name {
		t.Fatalf("Name: got=%v want=%q", got.Name, name)
	}
	if got.Phone == nil || *got.Phone != phone {
		t.Fatalf("Phone: got=%v want=%q", got.Phone, phone)
	}
	if got.Status == nil || *got.Status != models.CourierStatus(statusStr) {
		t.Fatalf("Status: got=%v want=%q", got.Status, models.CourierStatus(statusStr))
	}
	if got.Transport == nil || *got.Transport != models.TransportType(trStr) {
		t.Fatalf("Transport: got=%v want=%q", got.Transport, models.TransportType(trStr))
	}
}

func TestToCourierResponse(t *testing.T) {
	t.Parallel()

	m := models.Courier{
		ID:        10,
		Name:      "Bob",
		Phone:     "+79995553322",
		Status:    models.StatusPaused,
		Transport: models.TransportOnFoot, 
	}
	got := ToCourierResponse(m)

	if got.ID != m.ID {
		t.Fatalf("ID: got=%d want=%d", got.ID, m.ID)
	}
	if got.Name != m.Name {
		t.Fatalf("Name: got=%q want=%q", got.Name, m.Name)
	}
	if got.Phone != m.Phone {
		t.Fatalf("Phone: got=%q want=%q", got.Phone, m.Phone)
	}
	if got.Status != string(m.Status) {
		t.Fatalf("Status: got=%q want=%q", got.Status, string(m.Status))
	}
}

func TestToCourierResponseList(t *testing.T) {
	t.Parallel()

	m := models.Courier{
		ID:        3,
		Name:      "Eva",
		Status:    models.StatusAvailable,
		Transport: models.TransportScooter,
	}
	got := ToCourierResponseList(m)

	if got.ID != m.ID {
		t.Fatalf("ID: got=%d want=%d", got.ID, m.ID)
	}
	if got.Name != m.Name {
		t.Fatalf("Name: got=%q want=%q", got.Name, m.Name)
	}
	if got.Status != string(m.Status) {
		t.Fatalf("Status: got=%q want=%q", got.Status, string(m.Status))
	}
	if got.Transport != string(m.Transport) {
		t.Fatalf("Transport: got=%q want=%q", got.Transport, string(m.Transport))
	}
}
