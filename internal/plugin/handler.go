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

type moduleForm struct {
	Module string `form:"module" binding:"required"`
}

// LoadPlugin godoc
// @Summary Load a plugin
// @Description Load a plugin in the internal plugin system
// @Tags Plugin
// @Accept x-www-form-urlencoded
// @Produce json
// @Param module formData string true "name of the module"
// @Success 200
// @Failure 400 {object} apperrors.Message
// @Failure 409 {object} apperrors.Message
// @Router /plugin [post]
func (h *Handler) LoadPlugin(c *gin.Context) {
	var form moduleForm
	if err := c.ShouldBind(&form); err != nil {
		c.Error(apperrors.New(apperrors.TypeValidation, err.Error()))
		return
	}

	err := h.service.LoadPlugin(form.Module, nil)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusOK)
}

// UnloadPlugin godoc
// @Summary Unload a plugin
// @Description Unload the plugin in the internal system
// @Tags Plugin
// @Accept x-www-form-urlencoded
// @Produce json
// @Param module formData string true "name of the module"
// @Success 204
// @Failure 400 {object} apperrors.Message
// @Failure 404 {object} apperrors.Message
// @Router /plugin [delete]
func (h *Handler) UnloadPlugin(c *gin.Context) {
	var form moduleForm
	if err := c.ShouldBind(&form); err != nil {
		c.Error(apperrors.New(apperrors.TypeValidation, err.Error()))
		return
	}

	err := h.service.UnloadPlugin(form.Module)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) GetPlugin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"plugin": h.service.GetPlugins()})
}
