package helpers

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Response is the standard API response structure
type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ResponseSuccess sends a successful JSON response
func ResponseSuccess(ctx *gin.Context, code int, message string, data interface{}) {
	ctx.JSON(code, Response{
		Status:  code,
		Message: message,
		Data:    data,
	})
}

// ResponseError sends an error JSON response
func ResponseError(ctx *gin.Context, code int, message string) {
	ctx.JSON(code, Response{
		Status:  code,
		Message: message,
	})
}

// ResponseValidationError sends a validation error response with the first error message
func ResponseValidationError(ctx *gin.Context, code int, err error) {
	errs := ParseValidationErrors(err)

	// Return the first validation error
	var message string
	for _, msg := range errs {
		message = msg
		break
	}

	ctx.JSON(code, Response{
		Status:  code,
		Message: message,
	})
}

// ParseValidationErrors converts gin binding validation errors into a field-keyed error map
func ParseValidationErrors(err error) map[string]string {
	errs := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := toSnakeCase(e.Field())
			switch e.Tag() {
			case "required":
				errs[field] = fmt.Sprintf("Error, required %s", field)
			case "email":
				errs[field] = fmt.Sprintf("Error, %s must be a valid email", field)
			case "min":
				errs[field] = fmt.Sprintf("Error, %s must be at least %s", field, e.Param())
			case "max":
				errs[field] = fmt.Sprintf("Error, %s must be at most %s", field, e.Param())
			default:
				errs[field] = fmt.Sprintf("Error, %s failed on %s validation", field, e.Tag())
			}
		}
	} else {
		errs["body"] = err.Error()
	}

	return errs
}

// toSnakeCase converts a PascalCase or camelCase string to snake_case
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
