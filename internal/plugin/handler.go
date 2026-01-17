package plugin

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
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
	if modulePath == "" {
		_ = c.Error(apperrors.New(apperrors.TypeValidation, "le champ 'module' est requis"))
		return
	}

	err := h.service.LoadPlugin(modulePath, nil)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusOK)
}

func (h *Handler) UnloadPlugin(c *gin.Context) {
	modulePath := c.PostForm("module")
	if modulePath == "" {
		_ = c.Error(apperrors.New(apperrors.TypeValidation, "le champ 'module' est requis"))
		return
	}
	err := h.service.UnloadPlugin(modulePath)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetPlugin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"plugin": h.service.GetPlugins()})
}
