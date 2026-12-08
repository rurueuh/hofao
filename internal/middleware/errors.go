package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/go-hclog"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
)

func ErrorHandler(logger hclog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		err := c.Errors.Last()
		if err == nil {
			return
		}

		var appErr *apperrors.AppError
		if errors.As(err.Err, &appErr) {
			logger.Error("API Error", "type", appErr.Type, "message", appErr.Message, "original_error", appErr.Unwrap())

			switch appErr.Type {
			case apperrors.TypeValidation:
				c.JSON(http.StatusBadRequest, appErr)
			case apperrors.TypeNotFound:
				c.JSON(http.StatusNotFound, appErr)
			case apperrors.TypeConflict:
				c.JSON(http.StatusConflict, appErr)
			case apperrors.TypeUnauthorized:
				c.JSON(http.StatusUnauthorized, appErr)
			case apperrors.TypePermissionDenied:
				c.JSON(http.StatusForbidden, appErr)
			case apperrors.TypeTimeout:
				c.JSON(http.StatusGatewayTimeout, appErr)
			case apperrors.TypePluginExecution:
				c.JSON(http.StatusInternalServerError, appErr)
			default:
				c.JSON(http.StatusInternalServerError, appErr)
			}
			return
		}

		logger.Error("Unhandled Internal Error", "error", err.Err)
		c.JSON(http.StatusInternalServerError, apperrors.New(apperrors.TypeInternal, "unhandled internal error"))
	}
}
