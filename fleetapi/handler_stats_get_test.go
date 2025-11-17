package fleetapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func parseTime(iso string) time.Time {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		panic("invalid time format in test: " + iso)
	}
	return t
}

func TestProcessStatsGet_ValidDeviceWithStats(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	// Simulate heartbeats
	stat := store.Get(device1)
	stat.UpdateHeartbeat(parseTime("2025-11-12T15:00:00Z"))
	stat.UpdateHeartbeat(parseTime("2025-11-12T15:01:00Z"))
	stat.UpdateUpload(180_000_000_000) // 3 minutes in nanoseconds

	// actions
	status, resp := ProcessStatsGet(device1, store)

	// assert
	assert.Equal(t, http.StatusOK, status)

	statsResp, ok := resp.(GetDeviceStatsResponse)
	assert.True(t, ok, "Expected response to be of type GetDeviceStatsResponse")

	assert.Equal(t, "3m0s", statsResp.AvgUploadTime) // 3 minutes as string
	assert.Greater(t, statsResp.Uptime, 0.0)
	assert.LessOrEqual(t, statsResp.Uptime, 100.0)
}

func TestProcessStatsGet_ValidDeviceNoStats(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()
	store.Add(device1)

	// actions
	status, resp := ProcessStatsGet(device1, store)

	// assert
	assert.Equal(t, http.StatusNoContent, status)
	assert.Nil(t, resp)
}

func TestProcessStatsGet_DeviceNotFound(t *testing.T) {
	// preconditions
	store := NewDeviceStatsStore()

	// actions
	status, resp := ProcessStatsGet(device1, store)

	// assert
	assert.Equal(t, http.StatusNotFound, status, "Expected 404 for device not found")
	assert.NotNil(t, resp, "Expected error response for device not found")
}

func TestProcessStatsGet_MixedUptimeAndUpload(t *testing.T) {
	store := NewDeviceStatsStore()
	store.Add(device1)

	stat := store.Get(device1)
	stat.UpdateHeartbeat(parseTime("2025-11-12T15:50:00Z"))
	// 9 minutes after
	stat.UpdateHeartbeat(parseTime("2025-11-12T15:59:00Z"))

	// 3m30s
	stat.UpdateUpload(210_000_000_000)
	// 1m35s
	stat.UpdateUpload(95_000_000_000)

	status, resp := ProcessStatsGet(device1, store)

	assert.Equal(t, http.StatusOK, status)

	statsResp, ok := resp.(GetDeviceStatsResponse)
	assert.True(t, ok)
	assert.InDelta(t, 22.22222, statsResp.Uptime, 0.001)
	assert.Equal(t, "2m32.5s", statsResp.AvgUploadTime)
}

func TestProcessStatsGet_PanicRecovery(t *testing.T) {
	store := &panicStore{}

	status, resp := ProcessStatsGet(device1, store)

	assert.Equal(t, http.StatusInternalServerError, status, "Should return 500 on panic")

	errResp, ok := resp.(ErrorResponse)
	assert.True(t, ok, "Expected ErrorResponse type")
	assert.Equal(t, "internal server error", errResp.Msg)
}

// THIS IS KIND OF AN INTEGRATION TEST
// it spins up the Gin router and makes an HTTP request against it
func TestStatsGet_ResponseError(t *testing.T) {
	router := SetupRouter(devices_test_csv)

	req := httptest.NewRequest("GET", composePath(device_not_found, "stats"), nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
