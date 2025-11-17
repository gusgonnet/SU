package fleetapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleStatsGet(c *gin.Context, ctx *ServerContext) {
	deviceID := c.Param("device_id")

	status, resp := ProcessStatsGet(deviceID, ctx.Store)
	if resp != nil {
		c.JSON(status, resp)
	} else {
		c.Status(status)
	}
}

// handler logic extracted in a separate function for easier testing
// the contract in openapi.json specifies that this handler can respond with:
// - 200 OK -> the request was completed successfully
// - 204 No Content -> there is no data for the device
// - 404 Not Found -> the device was not found
// - 500 Internal Server Error -> an internal error occurred. Example: panic during processing
func ProcessStatsGet(deviceID string, store DeviceStatsGetter) (status int, resp any) {

	defer func() {
		if r := recover(); r != nil {
			slog.Error("Recovered from panic in ProcessStatsGet", "panic", r)
			status = http.StatusInternalServerError
			resp = ErrorResponse{Msg: "internal server error"}
		}
	}()

	stat := store.Get(deviceID)
	if stat == nil {
		slog.Debug("ProcessStatsGet - Returning", "httpCode", 404)
		return http.StatusNotFound, NotFoundResponse{Msg: "Device not found"}
	}

	// if there is no data for the device the code returns a 204
	if stat.Heartbeat.Count == 0 && stat.Upload.Count == 0 {
		slog.Debug("ProcessStatsGet - Returning", "httpCode", 204)
		return http.StatusNoContent, nil
	}

	resp = GetDeviceStatsResponse{
		AvgUploadTime: stat.AvgUploadTime().String(),
		Uptime:        stat.UptimePercent(),
	}
	status = http.StatusOK

	slog.Debug("ProcessStatsGet - Returning", "httpCode", 200)
	return
}
