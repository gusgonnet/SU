package fleetapi

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateHeartbeatRequest(t *testing.T) {
	jsonBody := `{}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidSentAt)
}

func TestValidateHeartbeatRequest_ZeroDate(t *testing.T) {
	jsonBody := `{"sent_at":"0001-01-01T00:00:00Z"}`
	var req HeartbeatRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidSentAt)
}
