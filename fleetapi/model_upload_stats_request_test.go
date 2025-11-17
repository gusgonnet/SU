package fleetapi

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateUploadStatsRequest_MissingField_SentAt(t *testing.T) {
	jsonBody := `{}`
	var req UploadStatsRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidSentAt)
}

func TestValidateUploadStatsRequest_MissingField_UploadTime(t *testing.T) {
	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z"
	}`
	var req UploadStatsRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidUploadTime)
}

func TestValidateUploadStatsRequest_ZeroDate(t *testing.T) {
	jsonBody := `{
		"sent_at":"0001-01-01T00:00:00Z",
		"upload_time":180000000000
	}`
	var req UploadStatsRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidSentAt)
}

func TestValidateUploadStatsRequest_NegativeUploadTime(t *testing.T) {
	jsonBody := `{
		"sent_at":"2025-11-12T15:04:05Z",
		"upload_time":-1800
	}`
	var req UploadStatsRequest

	err := DecodeInto(strings.NewReader(jsonBody), &req)

	assert.ErrorIs(t, err, ErrInvalidUploadTime)
}
