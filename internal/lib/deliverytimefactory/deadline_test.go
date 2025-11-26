package dtf

import (
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func TestDeliveryTimeFactory_For_KnownTypes(t *testing.T) {
	f := NewDeliveryTimeFactory()
	now := time.Date(2025, 1, 2, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		transport models.TransportType
		wantDelta time.Duration
	}{
		{"on_foot",  models.TransportOnFoot, 30 * time.Minute},
		{"scooter",  models.TransportScooter, 15 * time.Minute},
		{"car",      models.TransportCar, 5 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			algo, err := f.For(tt.transport)
			if err != nil {
				t.Fatalf("For(%v) unexpected err: %v", tt.transport, err)
			}
			got := algo.Deadline(now)
			want := now.Add(tt.wantDelta)
			if !got.Equal(want) {
				t.Fatalf("Deadline: got %v, want %v", got, want)
			}
		})
	}
}

func TestDeliveryTimeFactory_For_UnknownType(t *testing.T) {
	f := NewDeliveryTimeFactory()

	const unknown models.TransportType = "teleport"

	algo, err := f.For(unknown)
	if err == nil {
		t.Fatalf("For(%v) expected error, got algo=%T", unknown, algo)
	}
}

func TestDeliveryTime_IsPureFunction(t *testing.T) {
	f := NewDeliveryTimeFactory()
	algo, err := f.For(models.TransportScooter)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	a := algo.Deadline(now)
	b := algo.Deadline(now)
	if !a.Equal(b) {
		t.Fatalf("Deadline not deterministic: %v vs %v", a, b)
	}
}
