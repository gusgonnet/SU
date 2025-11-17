package fleetapi

import (
	"encoding/csv"
	"io"
	"os"
)

// Load devices from a CSV file (production usage)
func LoadDevicesCSVIntoStore(path string, store *DeviceStatsStore) {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := LoadDeviceIDsFromReader(f, store); err != nil {
		panic(err)
	}
}

// Reusable helper for testing or other in-memory CSV sources
func LoadDeviceIDsFromReader(r io.Reader, store *DeviceStatsStore) error {
	ids, err := readDeviceIDsFrom(r)
	if err != nil {
		return err
	}
	LoadDeviceIDsFromSlice(ids, store)
	return nil
}

// Load devices from an in-memory list
func LoadDeviceIDsFromSlice(ids []string, store *DeviceStatsStore) {
	for _, id := range ids {
		store.Add(id)
	}
}

func readDeviceIDsFrom(r io.Reader) ([]string, error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var ids []string
	for i, row := range records {
		if i == 0 && len(row) > 0 && row[0] == "device_id" {
			continue
		}
		if len(row) > 0 {
			ids = append(ids, row[0])
		}
	}
	return ids, nil
}
