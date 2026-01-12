package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
)

func Dispatcher(svc *plugin.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		entry, module, exists := svc.GetRoute(c.Request.Method, c.Request.URL.Path)
		if !exists {
			c.Next()
			return
		}

		params := make(map[string]any)
		for k, v := range c.Request.URL.Query() {
			params[k] = v[0]
		}

		mod := *module
		res, err := mod.CallFunc(c.Request.Context(), entry.TargetFunc, params)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		c.JSON(200, res)
		c.Abort()
	}
}
