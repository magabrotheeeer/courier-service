package dtocourier

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	require.NotNil(t, got)
	assert.Equal(t, in.Name, got.Name)
	assert.Equal(t, in.Phone, got.Phone)
	assert.Equal(t, models.CourierStatus(in.Status), got.Status)
	assert.Equal(t, models.TransportType(in.Transport), got.Transport)
}

func TestToCourierUpdate_NilStatusAndTransport(t *testing.T) {
	t.Parallel()

	name := "John"
	phone := "+79990000000"
	in := CourierUpdate{
		ID:        42,
		Name:      &name,
		Phone:     &phone,
		Status:    nil,
		Transport: nil,
	}

	got := ToCourierUpdate(in)

	require.NotNil(t, got)
	assert.Equal(t, in.ID, got.ID)
	require.NotNil(t, got.Name)
	require.NotNil(t, got.Phone)
	assert.Equal(t, name, *got.Name)
	assert.Equal(t, phone, *got.Phone)
	assert.Nil(t, got.Status)
	assert.Nil(t, got.Transport)
}

func TestToCourierUpdate_AllFields(t *testing.T) {
	t.Parallel()

	name := "Alice"
	phone := "+79991112233"
	statusStr := "busy"
	trStr := "scooter"

	in := CourierUpdate{
		ID:        7,
		Name:      &name,
		Phone:     &phone,
		Status:    &statusStr,
		Transport: &trStr,
	}

	got := ToCourierUpdate(in)

	require.NotNil(t, got)
	assert.Equal(t, 7, got.ID)
	require.NotNil(t, got.Name)
	require.NotNil(t, got.Phone)
	require.NotNil(t, got.Status)
	require.NotNil(t, got.Transport)

	assert.Equal(t, name, *got.Name)
	assert.Equal(t, phone, *got.Phone)
	assert.Equal(t, models.CourierStatus(statusStr), *got.Status)
	assert.Equal(t, models.TransportType(trStr), *got.Transport)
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

	require.NotNil(t, got)
	assert.Equal(t, m.ID, got.ID)
	assert.Equal(t, m.Name, got.Name)
	assert.Equal(t, m.Phone, got.Phone)
	assert.Equal(t, string(m.Status), got.Status)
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

	require.NotNil(t, got)
	assert.Equal(t, m.ID, got.ID)
	assert.Equal(t, m.Name, got.Name)
	assert.Equal(t, string(m.Status), got.Status)
	assert.Equal(t, string(m.Transport), got.Transport)
}
