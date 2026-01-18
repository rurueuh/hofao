package ping

import (
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

type PingResponse struct {
	Message string `json:"message" example:"pong"`
}

// Ping godoc
// @Summary Test Heartbeat
// @Description Get the status from the api
// @Tags System
// @Produce json
// @Success 200 {object} PingResponse
// @Router /ping [get]
func (h *Handler) Ping(c *gin.Context) {
	result := h.service.ExecutePing()
	c.JSON(200, gin.H{
		"message": result,
	})
}
