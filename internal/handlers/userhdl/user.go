package userhdl

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/internal/models/gerr"
	"github.com/rurueuh/hofaoAPI/internal/models/user"
	"github.com/rurueuh/hofaoAPI/internal/service/usersrv"
)

type UserHandler struct {
	svc *usersrv.UserService
}

func NewUserHandler(svc *usersrv.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		h.handleError(c, gerr.ErrMissingParam)
		return
	}

	userInfo, err := h.svc.GetUserInfo(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, userInfo)
}

func (h *UserHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, user.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	case errors.Is(err, user.ErrUserAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})

	case errors.Is(err, gerr.ErrMissingParam),
		errors.Is(err, gerr.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

	case errors.Is(err, gerr.ErrUnauthenticated):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": gerr.ErrInternal.Error()})
	}
}
