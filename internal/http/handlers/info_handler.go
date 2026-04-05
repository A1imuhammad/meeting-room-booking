package handlers

import (
	"meeting-room-booking/internal/http/dto"
	"net/http"
)

// Info godoc
// @Summary Service health info
// @Description Returns service status. Always responds with 200.
// @Tags System
// @Produce json
// @Success 200 {object} dto.StatusResponse
// @Router /_info [get]
func Info() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, dto.StatusResponse{Status: "ok"})
	}
}
