package courierservice

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func Test_validateID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{"zero", 0, true},
		{"negative", -1, true},
		{"ok", 123, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateID(tc.id)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func Test_validateNumber(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		phone   string
		wantErr bool
	}{
		{"ok", "+79991234567", false},
		{"no_plus", "79991234567", true},
		{"short", "+7999", true},
		{"letters", "+7999ABC4567", true},
		{"len_not_12", "+7999123456", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateNumber(tc.phone)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func Test_validateStatus(t *testing.T) {
	t.Parallel()

	ok := []models.CourierStatus{models.StatusAvailable, models.StatusBusy, models.StatusPaused}
	for _, st := range ok {
		t.Run(string(st), func(t *testing.T) {
			t.Parallel()
			assert.True(t, validateStatus(st), "expected status %q to be valid", st)
		})
	}
	assert.False(t, validateStatus(models.CourierStatus("weird")), "unexpected valid for weird status")
}

func Test_validateTransport(t *testing.T) {
	t.Parallel()

	ok := []models.TransportType{models.TransportOnFoot, models.TransportCar, models.TransportScooter}
	for _, tr := range ok {
		t.Run(string(tr), func(t *testing.T) {
			t.Parallel()
			assert.True(t, validateTransport(tr), "expected transport %q to be valid", tr)
		})
	}
	assert.False(t, validateTransport(models.TransportType("plane")), "unexpected valid for weird transport")
}

func Test_validateCourier(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		in      models.Courier
		wantErr bool
	}{
		{
			name: "ok",
			in: models.Courier{
				Name:      "John",
				Phone:     "+79991234567",
				Status:    models.StatusAvailable,
				Transport: models.TransportCar,
			},
			wantErr: false,
		},
		{
			name:    "empty_name",
			in:      models.Courier{Name: "   ", Phone: "+79991234567", Status: models.StatusAvailable},
			wantErr: true,
		},
		{
			name:    "bad_phone",
			in:      models.Courier{Name: "John", Phone: "123", Status: models.StatusAvailable},
			wantErr: true,
		},
		{
			name:    "bad_status",
			in:      models.Courier{Name: "John", Phone: "+79991234567", Status: "nope"},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateCourier(&tc.in)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func Test_validateCourierUpdate(t *testing.T) {
	t.Parallel()

	name := "Mike"
	phone := "+79991234567"
	st := models.StatusBusy
	tr := models.TransportScooter

	cases := []struct {
		name    string
		in      models.CourierUpdate
		wantErr bool
	}{
		{"bad_id_zero", models.CourierUpdate{ID: 0}, true},
		{"no_fields", models.CourierUpdate{ID: 1}, true},
		{"bad_name", models.CourierUpdate{ID: 1, Name: ptr("")}, true},
		{"bad_phone", models.CourierUpdate{ID: 1, Phone: ptr("123")}, true},
		{"bad_status", models.CourierUpdate{ID: 1, Status: (*models.CourierStatus)(ptr("oops"))}, true},
		{"bad_transport", models.CourierUpdate{ID: 1, Transport: (*models.TransportType)(ptr("plane"))}, true},
		{"ok_name", models.CourierUpdate{ID: 1, Name: &name}, false},
		{"ok_phone", models.CourierUpdate{ID: 1, Phone: &phone}, false},
		{"ok_status", models.CourierUpdate{ID: 1, Status: &st}, false},
		{"ok_transport", models.CourierUpdate{ID: 1, Transport: &tr}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateCourierUpdate(&tc.in)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
