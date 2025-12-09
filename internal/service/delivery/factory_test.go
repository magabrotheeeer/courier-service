package deliveryservice

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func TestDeliveryTimeFactory_For_KnownTypes(t *testing.T) {
	t.Parallel()

	f := NewFactory()
	now := time.Date(2025, 1, 2, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		transport models.TransportType
		wantDelta time.Duration
	}{
		{"on_foot", models.TransportOnFoot, 30 * time.Minute},
		{"scooter", models.TransportScooter, 15 * time.Minute},
		{"car", models.TransportCar, 5 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			algo := f.For(tt.transport)

			got := algo.Deadline(now)
			want := now.Add(tt.wantDelta)
			assert.True(t, got.Equal(want), "Deadline: got=%v want=%v", got, want)
		})
	}
}

func TestDeliveryTime_IsPureFunction(t *testing.T) {
	t.Parallel()

	f := NewFactory()
	algo := f.For(models.TransportScooter)

	now := time.Unix(1700000000, 0)
	a := algo.Deadline(now)
	b := algo.Deadline(now)
	assert.True(t, a.Equal(b), "Deadline not deterministic: %v vs %v", a, b)
}
