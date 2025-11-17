package fleetapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessStatsPost_ValidDevice(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z",
		"upload_time":180000000000
	}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessStatsPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusNoContent, status)
	assert.Nil(t, resp)
}

func TestProcessStatsPost_DeviceNotFound(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()

	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z",
		"upload_time":180000000000
		}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessStatsPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusNotFound, status, "Expected 404 for device not found")
	assert.NotNil(t, resp, "Expected error response for device not found")
}

func TestProcessStatsPost_InvalidJson(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	jsonBody := `{"invalid-json"}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessStatsPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusInternalServerError, status, "Expected 500 for invalid JSON")
	assert.NotNil(t, resp, "Expected error response for invalid JSON")
}

func TestProcessStatsPost_Panic(t *testing.T) {
	// preconditions
	jsonBody := `{
		"sent_at": "2025-11-12T15:04:05Z",
		"upload_time": 180000000000
	}`
	bodyReader := strings.NewReader(jsonBody)

	// actions
	status, resp := ProcessStatsPost(device1, bodyReader, &panicStore{})

	// assert
	assert.Equal(t, http.StatusInternalServerError, status)
	errResp, ok := resp.(ErrorResponse)
	assert.True(t, ok, "Expected ErrorResponse")
	assert.Equal(t, "internal server error", errResp.Msg)
}

// THIS IS KIND OF AN INTEGRATION TEST
func TestStatsPost_ResponseError(t *testing.T) {

	router := SetupRouter(devices_test_csv)

	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z",
		"upload_time":180000000000
	}`
	req := httptest.NewRequest("POST", composePath(device_not_found, "stats"), strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
