package fleetapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessHeartbeatPost_ValidDevice(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z"}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessHeartbeatPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusNoContent, status)
	assert.Nil(t, resp)
}

func TestProcessHeartbeatPost_DeviceNotFound(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()

	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z"}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessHeartbeatPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusNotFound, status, "Expected 404 for device not found")
	assert.NotNil(t, resp, "Expected error response for device not found")
}

func TestProcessHeartbeatPost_InvalidJson(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	jsonBody := `{"invalid-json"}`
	bodyReader := bytes.NewBufferString(jsonBody)

	// actions
	status, resp := ProcessHeartbeatPost(device1, bodyReader, store)

	// assert
	assert.Equal(t, http.StatusInternalServerError, status, "Expected 500 for invalid JSON")
	assert.NotNil(t, resp, "Expected error response for invalid JSON")
}

func TestProcessHeartbeatPost_Panic(t *testing.T) {
	// preconditions
	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z"}`
	bodyReader := strings.NewReader(jsonBody)

	// actions
	status, resp := ProcessHeartbeatPost(device1, bodyReader, &panicStore{})

	// assert
	assert.Equal(t, http.StatusInternalServerError, status)
	errResp, ok := resp.(ErrorResponse)
	assert.True(t, ok, "Expected ErrorResponse")
	assert.Equal(t, "internal server error", errResp.Msg)
}

// THIS IS KIND OF AN INTEGRATION TEST
func TestHeartbeat_ResponseError(t *testing.T) {

	router := SetupRouter(devices_test_csv)

	jsonBody := `{"sent_at":"0"}`
	req := httptest.NewRequest("POST", composePath(device1, "heartbeat"), strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
