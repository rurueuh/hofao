package plugin

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// Ping godoc
// @Summary Tester la disponibilité
// @Description Récupère le statut du serveur
// @Tags System
// @Produce json
// @Success 200 {object} PingResponse
// @Router /LoadPlugin [get]
func (h *Handler) LoadPlugin(c *gin.Context) {
	modulePath := c.PostForm("module")
	fmt.Printf("module enable: %s\n", modulePath)
	result := h.service.LoadPlugin(modulePath)
	c.JSON(200, gin.H{
		"message": result,
	})
}

func (h *Handler) UnloadPlugin(c *gin.Context) {
	modulePath := c.PostForm("module")
	fmt.Printf("module disable: %s\n", modulePath)
	err := h.service.UnloadPlugin(modulePath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetPlugin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"plugin": "h.service.GetPlugins()"})
}
