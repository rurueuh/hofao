package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/qri-io/jsonschema"
	"github.com/rurueuh/hofaoAPI/internal/plugin"
	"github.com/rurueuh/hofaoAPI/pkg/apperrors"
)

func convertToType(v string, targetType string) any {
	switch targetType {
	case "boolean":
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
		v = strings.ToLower(v)
		return v == "on" || v == "1" || v == "yes"
	case "integer":
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	case "number":
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return v
}

func applyDefaults(schemaStr string, data map[string]any) {
	var schema struct {
		Properties map[string]struct {
			Properties map[string]struct {
				Type    any `json:"type"`
				Default any `json:"default"`
				Items   struct {
					Type string `json:"type"`
				} `json:"items"`
			} `json:"properties"`
		} `json:"properties"`
	}

	if err := json.Unmarshal([]byte(schemaStr), &schema); err != nil {
		return
	}

	for category, content := range schema.Properties {
		if _, ok := data[category]; !ok {
			data[category] = make(map[string]any)
		}
		targetMap := data[category].(map[string]any)

		for key, prop := range content.Properties {
			val, exists := targetMap[key]

			expectedType := ""
			switch t := prop.Type.(type) {
			case string:
				expectedType = t
			case []any:
				if len(t) > 0 {
					expectedType = t[0].(string)
				}
			}

			if (!exists || (val == "" && expectedType != "string")) && prop.Default != nil {
				targetMap[key] = prop.Default
				continue
			}

			if strVal, ok := val.(string); ok && strVal != "" {
				targetMap[key] = convertToType(strVal, expectedType)
			} else if sliceVal, ok := val.([]string); ok && expectedType == "array" {
				convertedSlice := make([]any, len(sliceVal))
				for i, item := range sliceVal {
					convertedSlice[i] = convertToType(item, prop.Items.Type)
				}
				targetMap[key] = convertedSlice
			}
		}
	}
}

func abortWithError(c *gin.Context, status int, err *apperrors.AppError) {
	c.AbortWithStatusJSON(status, err)
}

func Dispatcher(svc *plugin.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		entry, schema, module, exists := svc.GetRoute(c.Request.Method, c.Request.URL.Path)
		if !exists {
			c.Next()
			return
		}

		queryParams := make(map[string]any)
		for k, v := range c.Request.URL.Query() {
			if len(v) > 0 {
				queryParams[k] = v[0]
			}
		}

		formData := make(map[string]any)
		c.Request.ParseMultipartForm(32 << 20)
		for k, v := range c.Request.PostForm {
			if len(v) > 0 {
				formData[k] = v[0]
			}
		}

		if schema != nil && schema.ParamsSchema != "" {
			inputToValidate := map[string]any{
				"query": queryParams,
				"form":  formData,
			}

			applyDefaults(schema.ParamsSchema, inputToValidate)
			inputJSON, err := json.Marshal(inputToValidate)
			if err != nil {
				abortWithError(c, http.StatusInternalServerError, apperrors.Wrap(err, apperrors.TypeInternal, "failed to marshal input for validation"))
				return
			}

			rs := &jsonschema.Schema{}
			if err := json.Unmarshal([]byte(schema.ParamsSchema), rs); err != nil {
				abortWithError(c, http.StatusInternalServerError, apperrors.Wrap(err, apperrors.TypePluginExecution, "invalid schema provided by plugin: "+err.Error()))
				return
			}

			validationErrs, err := rs.ValidateBytes(context.Background(), inputJSON)
			if err != nil {
				abortWithError(c, http.StatusInternalServerError, apperrors.Wrap(err, apperrors.TypeInternal, "schema validation failed: "+err.Error()))
				return
			}

			if len(validationErrs) > 0 {
				details := make([]string, 0, len(validationErrs))
				for _, vErr := range validationErrs {
					vErr.Message = strings.ReplaceAll(vErr.Message, "\"", "'")
					details = append(details, vErr.Message)
				}

				abortWithError(c, http.StatusBadRequest, apperrors.New(apperrors.TypeValidation, "bad parameters").WithDetails(details))
				return
			}
		}

		mod := *module
		res, code, err := mod.CallFunc(c.Request.Context(), entry.TargetFunc, queryParams, formData)
		if err != nil {
			abortWithError(c, http.StatusInternalServerError, apperrors.Wrap(err, apperrors.TypePluginExecution, err.Error()))
			return
		}

		c.JSON(code, res)
		c.Abort()
	}
}
