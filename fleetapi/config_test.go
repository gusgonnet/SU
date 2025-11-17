package fleetapi

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadDeviceIDsFrom(t *testing.T) {
	// Create a mock CSV file
	csvData := `
device_id
99-00-88-77-32-10
56-56-56-67-67-67
`

	reader := strings.NewReader(csvData)

	// actions
	ids, err := readDeviceIDsFrom(reader)

	// assert
	assert.NoError(t, err)
	assert.Equal(t, []string{"99-00-88-77-32-10", "56-56-56-67-67-67"}, ids)
}

func TestReadDeviceIDsFrom_BadFormat(t *testing.T) {
	reader := strings.NewReader("\"missing a quote")
	ids, err := readDeviceIDsFrom(reader)
	assert.Error(t, err)
	assert.Nil(t, ids)
}

func TestLoadDeviceIDsFromReader(t *testing.T) {
	csv := `
device_id
99-00-88-77-32-10
56-56-56-67-67-67
`
	reader := strings.NewReader(csv)
	store := NewDeviceStatsStore()

	err := LoadDeviceIDsFromReader(reader, store)

	assert.NoError(t, err)
	assert.NotNil(t, store.Get("99-00-88-77-32-10"))
	assert.NotNil(t, store.Get("56-56-56-67-67-67"))
}

func TestLoadDeviceIDsFromSlice(t *testing.T) {
	ids := []string{"dev1", "dev2", "dev3"}
	store := NewDeviceStatsStore()

	LoadDeviceIDsFromSlice(ids, store)

	for _, id := range ids {
		assert.NotNil(t, store.Get(id), "Expected device ID to be loaded: "+id)
	}
}
