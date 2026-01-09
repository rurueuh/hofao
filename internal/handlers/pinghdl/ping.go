package pinghdl

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PingHandler struct{}

func NewPingHandler() *PingHandler {
	return &PingHandler{}
}

type pingResponse struct {
	Message string `json:"message" example:"pong"`
}

// @Summary Vérifier l'état de l'API
// @Description Renvoie "pong" si le service est opérationnel
// @Tags system
// @Produce json
// @Success 200 {object} pingResponse
// @Router /ping [get]
func (h *PingHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, pingResponse{Message: "pong"})
}
