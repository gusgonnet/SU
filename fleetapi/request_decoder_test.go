package fleetapi

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDecodeInto_ValidJSON(t *testing.T) {
	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z"}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.NoError(t, err)
	assert.Equal(t, time.Date(2025, 11, 12, 15, 4, 5, 0, time.UTC), req.SentAt)
}

func TestDecodeInto_InvalidValue(t *testing.T) {
	jsonBody := `{"sent_at":"invalid-date"}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidJSON)
}

func TestDecodeInto_InvalidField(t *testing.T) {
	jsonBody := `{"invalid":"2025-11-12T15:04:05Z"}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidJSON)
}

func TestDecodeInto_InvalidExtraField(t *testing.T) {
	jsonBody := `{"sent_at":"2025-11-12T15:04:05Z","extra":"value"}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidJSON)
}
