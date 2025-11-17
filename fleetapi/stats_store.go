package fleetapi

import (
	"log/slog"
	"math"
	"sync"
	"time"
)

type ServerContext struct {
	Store *DeviceStatsStore
}

// helps on mocking when unit testing
type DeviceStatsGetter interface {
	Get(id string) *DeviceStats
}

type HeartbeatInfo struct {
	First time.Time
	Last  time.Time
	Count int
}

type UploadInfo struct {
	Count int
	Sum   int64
}

type DeviceStats struct {
	mu        sync.Mutex
	ID        string
	Heartbeat HeartbeatInfo
	Upload    UploadInfo
}

type DeviceStatsStore struct {
	mu    sync.Mutex
	stats map[string]*DeviceStats
}

func NewDeviceStatsStore() *DeviceStatsStore {
	return &DeviceStatsStore{
		stats: make(map[string]*DeviceStats),
	}
}

func (s *DeviceStatsStore) Get(id string) *DeviceStats {
	s.mu.Lock()
	defer s.mu.Unlock()

	stat, exists := s.stats[id]
	if !exists {
		return nil
	}
	return stat
}

func (s *DeviceStatsStore) Add(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.stats[id]; !exists {
		slog.Debug("Adding device", "device_id", id)
		s.stats[id] = &DeviceStats{ID: id}
	} else {
		slog.Warn("Device already exists", "device_id", id)
	}

}

func (ds *DeviceStats) UpdateHeartbeat(t time.Time) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	ds.Heartbeat.Count++

	// If First is zero or the new time is earlier than First, update First
	if ds.Heartbeat.First.IsZero() || t.Before(ds.Heartbeat.First) {
		ds.Heartbeat.First = t
	}

	// If the new time is later than Last, update Last
	if t.After(ds.Heartbeat.Last) {
		ds.Heartbeat.Last = t
	}
}

func (ds *DeviceStats) UpdateUpload(durationNs int64) {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	ds.Upload.Count++
	ds.Upload.Sum += durationNs
}

func (ds *DeviceStats) AvgUploadTime() time.Duration {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if ds.Upload.Count == 0 {
		return 0
	}
	return time.Duration(ds.Upload.Sum / int64(ds.Upload.Count))
}

func (ds *DeviceStats) UptimePercent() float64 {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if ds.Heartbeat.Count == 0 {
		return 0
	}

	totalMinutes := int(ds.Heartbeat.Last.Sub(ds.Heartbeat.First).Minutes())
	if totalMinutes <= 0 {
		return 100.0
	}

	// protect the code from invalid percentage above 100
	// example: 2 heartbeats separated by one minute can produce 200% which is far from desirable
	uptime := (float64(ds.Heartbeat.Count) / float64(totalMinutes)) * 100
	return math.Min(uptime, 100.0)
}
