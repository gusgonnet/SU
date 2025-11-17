package fleetapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// These are the exact same as on the file devices_test.csv
// This duplication is not ideal, however it felt silly to load a csv file on each test
// (even though that is what is happening on the system under test - aka the go app)
const device1 = "12-23-44-55-66-77"
const device_not_found = "98-76-54-32-10-00"
const devices_test_csv = "devices_test.csv"
const api_prefix_test = "/api/v1/devices"

func composePath(deviceID, endpoint string) string {
	return fmt.Sprintf("%s/%s/%s", api_prefix_test, deviceID, endpoint)
}

func TestServerInvalidPath(t *testing.T) {

	router := SetupRouter(devices_test_csv)
	req := httptest.NewRequest("GET", composePath(device1, "invalid"), nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHeartbeat(t *testing.T) {

	router := SetupRouter(devices_test_csv)

	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z"}`
	req := httptest.NewRequest("POST", composePath(device1, "heartbeat"), strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestStatsPost(t *testing.T) {

	router := SetupRouter(devices_test_csv)

	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z",
		"upload_time":180000000000
	}`
	req := httptest.NewRequest("POST", composePath(device1, "stats"), strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestStatsGet_DeviceNotFound(t *testing.T) {

	router := SetupRouter(devices_test_csv)

	req := httptest.NewRequest("GET", composePath(device1, "stats"), nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}
