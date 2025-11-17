package fleetapi

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// mock store that ALWAYS panics inside Get() - used in the handlers panic tests
type panicStore struct{}

// used in the handlers panic tests
func (p *panicStore) Get(id string) *DeviceStats {
	panic("simulated panic from panicStore.Get")
}

func TestDeviceStats_UpdateHeartbeat_OrderMatters(t *testing.T) {
	ds := &DeviceStats{}

	t1 := time.Date(2025, 11, 12, 15, 0, 0, 0, time.UTC)
	t2 := t1.Add(1 * time.Minute)
	// out-of-order (one minute early)
	t3 := t1.Add(-1 * time.Minute)

	ds.UpdateHeartbeat(t1)
	ds.UpdateHeartbeat(t2)
	// this should update First, not Last
	ds.UpdateHeartbeat(t3)

	assert.Equal(t, 3, ds.Heartbeat.Count)
	assert.Equal(t, t3, ds.Heartbeat.First)
	assert.Equal(t, t2, ds.Heartbeat.Last)
}

func TestDeviceStats_UptimePercent_Calculation(t *testing.T) {
	ds := &DeviceStats{}

	// 3 heartbeats in 4 minutes
	start := time.Date(2025, 11, 12, 15, 0, 0, 0, time.UTC)
	ds.UpdateHeartbeat(start)
	ds.UpdateHeartbeat(start.Add(2 * time.Minute))
	ds.UpdateHeartbeat(start.Add(4 * time.Minute))

	// Calculate uptime percentage
	uptime := ds.UptimePercent()

	assert.InDelta(t, 75.0, uptime, 0.001)
}

func TestDeviceStats_UptimePercent_ClampTo100(t *testing.T) {
	ds := &DeviceStats{}

	// 2 heartbeats in 1 minute
	start := time.Date(2025, 11, 12, 15, 0, 0, 0, time.UTC)
	ds.UpdateHeartbeat(start)
	ds.UpdateHeartbeat(start.Add(1 * time.Minute))

	uptime := ds.UptimePercent()

	// should get clamped to 100%
	assert.Equal(t, 100.0, uptime)
}

func TestDeviceStats_UptimePercent_0minutes(t *testing.T) {
	ds := &DeviceStats{}

	// 2 heartbeats in the same minute
	start := time.Date(2025, 11, 12, 15, 0, 0, 0, time.UTC)
	ds.UpdateHeartbeat(start)
	ds.UpdateHeartbeat(start)

	uptime := ds.UptimePercent()

	// should get clamped to 100%
	assert.Equal(t, 100.0, uptime)
}

func TestDeviceStats_AvgUploadTime(t *testing.T) {
	ds := &DeviceStats{}

	// 3 min
	ds.UpdateUpload(180_000_000_000)
	// 2 min
	ds.UpdateUpload(120_000_000_000)

	expected := (180_000_000_000 + 120_000_000_000) / 2
	assert.Equal(t, time.Duration(expected), ds.AvgUploadTime())
}

func TestDeviceStatsStore_AddAndGet(t *testing.T) {
	store := NewDeviceStatsStore()
	store.Add(device1)

	ds := store.Get(device1)
	assert.NotNil(t, ds)
	assert.Equal(t, device1, ds.ID)

	// a duplicate add call should not break this
	store.Add(device1)

	assert.Equal(t, 1, len(store.stats))
}

func TestDeviceStats_AvgUploadTime_ZeroUploads(t *testing.T) {
	ds := &DeviceStats{}
	assert.Equal(t, time.Duration(0), ds.AvgUploadTime())
}

func TestDeviceStats_UptimePercent_ZeroHeartbeats(t *testing.T) {
	ds := &DeviceStats{}
	assert.Equal(t, 0.0, ds.UptimePercent())
}

func TestDeviceStats_AvgUploadTime_MixedDurations(t *testing.T) {
	ds := &DeviceStats{}
	// 2m30s
	ds.UpdateUpload(150_000_000_000)
	// 1m5s
	ds.UpdateUpload(65_000_000_000)
	// 1m40s
	ds.UpdateUpload(100_000_000_000)

	avg := ds.AvgUploadTime()
	// avg = 1m45s
	assert.Equal(t, time.Duration(105_000_000_000), avg)
}
