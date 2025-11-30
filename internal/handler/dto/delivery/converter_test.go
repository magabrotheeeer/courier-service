package dtodelivery

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	require.NotNil(t, got)
	assert.Equal(t, in.CourierID, got.CourierID)
	assert.Equal(t, in.OrderID, got.OrderID)
	assert.Equal(t, string(in.Transport), got.Transport)
	assert.True(t, got.DeliveryDeadline.Equal(in.Deadline))
}

func TestToDeliveryResponseUnassign(t *testing.T) {
	t.Parallel()

	in := models.Delivery{
		CourierID: 42,
		OrderID:   "o-999",
	}

	got := ToDeliveryResponseUnassign(in)

	require.NotNil(t, got)
	assert.Equal(t, in.OrderID, got.OrderID)
	assert.Equal(t, in.CourierID, got.CourierID)
	assert.Equal(t, "unassigned", got.Status)
}
