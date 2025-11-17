package fleetapi

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// this handler receives heartbeat POSTs from devices
func HandleHeartbeatPost(c *gin.Context, ctx *ServerContext) {
	deviceID := c.Param("device_id")

	status, resp := ProcessHeartbeatPost(deviceID, c.Request.Body, ctx.Store)

	if resp != nil {
		c.JSON(status, resp)
	} else {
		c.Status(status)
	}
}

// handler logic extracted in a separate function for easier testing
// the contract in openapi.json specifies that this message can respond with:
// - 204 No Content -> the request was completed successfully
// - 404 Not Found -> the device was not found
// - 500 Internal Server Error -> an internal error occurred, example JSON parsing error
func ProcessHeartbeatPost(deviceID string, requestBody io.Reader, store DeviceStatsGetter) (status int, resp any) {

	defer func() {
		if r := recover(); r != nil {
			slog.Error("Recovered from panic in ProcessStatsGet", "panic", r)
			status = http.StatusInternalServerError
			resp = ErrorResponse{Msg: "internal server error"}
		}
	}()

	var body HeartbeatRequest
	if err := DecodeInto(requestBody, &body); err != nil {
		slog.Debug("ProcessHeartbeatPost - Returning", "httpCode", 500, "msg", err.Error())
		return http.StatusInternalServerError, ErrorResponse{Msg: err.Error()}
	}

	stat := store.Get(deviceID)
	if stat == nil {
		slog.Debug("ProcessHeartbeatPost - Returning", "httpCode", 404)
		return http.StatusNotFound, NotFoundResponse{Msg: "Device not found"}
	}

	stat.UpdateHeartbeat(body.SentAt)
	slog.Debug("ProcessHeartbeatPost - Returning", "httpCode", 204)
	return http.StatusNoContent, nil
}
