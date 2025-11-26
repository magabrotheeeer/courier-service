package courierservice

import (
	"testing"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

func Test_validateID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		id   int64
		wantErr bool
	}{
		{"zero", 0, true},
		{"negative", -1, true},
		{"ok", 123, false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateID(tc.id)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateID err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func Test_validateNumber(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		phone string
		wantErr bool
	}{
		{"ok", "+79991234567", false},
		{"no_plus", "79991234567", true},
		{"short", "+7999", true},
		{"letters", "+7999ABC4567", true},
		{"len_not_12", "+7999123456", true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateNumber(tc.phone)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateNumber(%q) err=%v, wantErr=%v", tc.phone, err, tc.wantErr)
			}
		})
	}
}

func Test_validateStatus(t *testing.T) {
	t.Parallel()

	ok := []models.CourierStatus{models.StatusAvailable, models.StatusBusy, models.StatusPaused}
	for _, st := range ok {
		st := st
		t.Run(string(st), func(t *testing.T) {
			t.Parallel()
			if !validateStatus(st) {
				t.Fatalf("expected status %q to be valid", st)
			}
		})
	}
	if validateStatus(models.CourierStatus("weird")) {
		t.Fatalf("unexpected valid for weird status")
	}
}

func Test_validateTransport(t *testing.T) {
	t.Parallel()

	ok := []models.TransportType{models.TransportOnFoot, models.TransportCar, models.TransportScooter}
	for _, tr := range ok {
		tr := tr
		t.Run(string(tr), func(t *testing.T) {
			t.Parallel()
			if !validateTransport(tr) {
				t.Fatalf("expected transport %q to be valid", tr)
			}
		})
	}
	if validateTransport(models.TransportType("plane")) {
		t.Fatalf("unexpected valid for weird transport")
	}
}

func Test_validateCourier(t *testing.T) {
	t.Parallel()

	now := time.Now() // просто чтобы показать, что импорт time есть; не обязателен

	cases := []struct {
		name string
		in   models.Courier
		wantErr bool
	}{
		{
			"ok",
			models.Courier{
				Name:   "John",
				Phone:  "+79991234567",
				Status: models.StatusAvailable,
				Transport: models.TransportCar,
			},
			false,
		},
		{"empty_name", models.Courier{Name: "   ", Phone: "+79991234567", Status: models.StatusAvailable}, true},
		{"bad_phone", models.Courier{Name: "John", Phone: "123", Status: models.StatusAvailable}, true},
		{"bad_status", models.Courier{Name: "John", Phone: "+79991234567", Status: "nope"}, true},
	}
	_ = now // silence linter if unused
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateCourier(&tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateCourier err=%v, wantErr=%v", err, tc.wantErr)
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
		name string
		in   models.CourierUpdate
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
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateCourierUpdate(&tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateCourierUpdate err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
