//go:build integration
// +build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dtocourier "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/dto/courier"
	dtodelivery "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/dto/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/integration/testenv"
)

func Test_E2E_Courier_and_Delivery(t *testing.T) {
	pg := testenv.StartPostgres(t)
	defer pg.Close(t)

	app, err := testenv.Wire(pg)
	require.NoError(t, err)

	s := httptest.NewServer(app.Router)
	defer s.Close()

	// 1) Create courier
	create := dtocourier.CourierCreate{
		Name:      "Mike",
		Phone:     "+79991234567",
		Status:    "available",
		Transport: "scooter",
	}
	body, _ := json.Marshal(create)
	resp, err := http.Post(s.URL+"/courier", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	_ = resp.Body.Close()
	id := int(created["id"].(float64))
	require.True(t, id > 0)

	// 2) Get courier by id
	resp, err = http.Get(s.URL + "/courier/" + (fmtInt(id)))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var one dtocourier.CourierResponseList
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&one))
	_ = resp.Body.Close()
	assert.Equal(t, id, one.ID)
	assert.Equal(t, "Mike", one.Name)
	assert.Equal(t, "available", one.Status)
	assert.Equal(t, "scooter", one.Transport)

	// 3) List couriers
	resp, err = http.Get(s.URL + "/couriers")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var list []dtocourier.CourierResponseList
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))
	_ = resp.Body.Close()
	require.True(t, len(list) >= 1)

	// 4) Assign delivery
	assignReq := dtodelivery.DeliveryRequst{OrderID: "order-1"}
	assignBody, _ := json.Marshal(assignReq)
	resp, err = http.Post(s.URL+"/delivery/assign", "application/json", bytes.NewReader(assignBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var assign dtodelivery.DeliveryResponseAssign
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&assign))
	_ = resp.Body.Close()
	assert.Equal(t, "order-1", assign.OrderID)
	assert.Equal(t, id, assign.CourierID)
	assert.Equal(t, "scooter", assign.Transport)
	assert.WithinDuration(t, time.Now().UTC().Add(15*time.Minute), assign.DeliveryDeadline, 5*time.Second)


	// 5) Unassign delivery
	unassignReq := dtodelivery.DeliveryRequst{OrderID: "order-1"}
	unBody, _ := json.Marshal(unassignReq)
	resp, err = http.Post(s.URL+"/delivery/unassign", "application/json", bytes.NewReader(unBody))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var un dtodelivery.DeliveryResponseUnassign
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&un))
	_ = resp.Body.Close()
	assert.Equal(t, "order-1", un.OrderID)
	assert.Equal(t, id, un.CourierID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cnt int
	require.NoError(t,
		pg.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM delivery WHERE order_id='order-1'`).Scan(&cnt),
	)
	assert.Equal(t, 0, cnt, "после unassign запись должна быть удалена")
}

func fmtInt(n int) string { return fmt.Sprintf("%d", n) }
