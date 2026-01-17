package middleware

import (
	"context"
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/qri-io/jsonschema"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
)

func Dispatcher(svc *plugin.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		entry, schema, module, exists := svc.GetRoute(c.Request.Method, c.Request.URL.Path)
		if !exists {
			c.Next()
			return
		}

		params := make(map[string]any)
		for k, v := range c.Request.URL.Query() {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}

		if schema != nil && schema.ParamsSchema != "" {
			paramsJSON, err := json.Marshal(params)
			if err != nil {
				c.JSON(500, gin.H{"error": "Failed to marshal params for validation"})
				c.Abort()
				return
			}

			rs := &jsonschema.Schema{}
			if err := json.Unmarshal([]byte(schema.ParamsSchema), rs); err != nil {
				c.JSON(500, gin.H{"error": "Invalid schema provided by plugin"})
				c.Abort()
				return
			}

			validationErrs, err := rs.ValidateBytes(context.Background(), paramsJSON)
			if err != nil {
				c.JSON(500, gin.H{"error": "Error during schema validation: " + err.Error()})
				c.Abort()
				return
			}

			if len(validationErrs) > 0 {
				c.JSON(400, gin.H{
					"error":             "Request parameters do not match schema",
					"validation_errors": validationErrs,
				})
				c.Abort()
				return
			}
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
