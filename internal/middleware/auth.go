package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
)

func AuthMiddleware(validToken [32]byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apperrors.New(apperrors.TypeUnauthorized, "missing Authorization header"))
			return
		}

		split := strings.SplitN(token, " ", 2)

		if len(split) != 2 || !strings.EqualFold(split[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apperrors.New(apperrors.TypeUnauthorized, "expected \"Bearer <token>\""))
			return
		}

		inputToken := sha256.Sum256([]byte(split[1]))
		if subtle.ConstantTimeCompare(inputToken[:], validToken[:]) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, apperrors.New(apperrors.TypeUnauthorized, "invalid token"))
			return
		}

		c.Next()
	}
}
