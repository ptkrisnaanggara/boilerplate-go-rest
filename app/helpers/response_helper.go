package helpers

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	"boilerplate-go-rest/app/apperror"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ==============================
// Standard API Response
// ==============================

// Response is the standard API success response structure
type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// ResponseSuccess sends a successful JSON response
func ResponseSuccess(ctx *gin.Context, code int, message string, data interface{}) {
	ctx.JSON(code, Response{
		Status:  code,
		Message: message,
		Data:    data,
	})
}

// ResponseSuccessWithMeta sends a successful JSON response with pagination meta
func ResponseSuccessWithMeta(ctx *gin.Context, code int, message string, data interface{}, meta interface{}) {
	ctx.JSON(code, Response{
		Status:  code,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

// ResponseError sends an error JSON response using AppError
func ResponseError(ctx *gin.Context, err *apperror.AppError) {
	ctx.JSON(err.HTTPStatus, gin.H{
		"status":  err.HTTPStatus,
		"code":    err.Code,
		"message": err.Message,
		"detail":  err.Detail,
		"fields":  err.Fields,
	})
}

// ResponseErrorSimple sends a simple error response (backward compat)
func ResponseErrorSimple(ctx *gin.Context, code int, message string) {
	ctx.JSON(code, gin.H{
		"status":  code,
		"message": message,
	})
}

// ==============================
// Validation Error Handling
// ==============================

// HandleValidationError parses validation errors and returns a proper AppError
func HandleValidationError(err error) *apperror.AppError {
	fields := ParseValidationErrors(err)
	// Get first error message for the main message
	var firstMsg string
	for _, msg := range fields {
		firstMsg = msg
		break
	}
	if firstMsg == "" {
		firstMsg = "Validation failed"
	}
	return apperror.Validation(firstMsg, fields)
}

// ParseValidationErrors converts gin binding validation errors into a field-keyed error map
func ParseValidationErrors(err error) map[string]string {
	errs := make(map[string]string)

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			field := toSnakeCase(e.Field())
			switch e.Tag() {
			case "required":
				errs[field] = fmt.Sprintf("%s is required", field)
			case "email":
				errs[field] = fmt.Sprintf("%s must be a valid email address", field)
			case "min":
				errs[field] = fmt.Sprintf("%s must be at least %s characters", field, e.Param())
			case "max":
				errs[field] = fmt.Sprintf("%s must be at most %s characters", field, e.Param())
			case "oneof":
				errs[field] = fmt.Sprintf("%s must be one of: %s", field, e.Param())
			case "uuid":
				errs[field] = fmt.Sprintf("%s must be a valid UUID", field)
			case "url":
				errs[field] = fmt.Sprintf("%s must be a valid URL", field)
			case "gte":
				errs[field] = fmt.Sprintf("%s must be greater than or equal to %s", field, e.Param())
			case "lte":
				errs[field] = fmt.Sprintf("%s must be less than or equal to %s", field, e.Param())
			default:
				errs[field] = fmt.Sprintf("%s failed on %s validation", field, e.Tag())
			}
		}
	} else {
		errs["body"] = err.Error()
	}

	return errs
}

// BindAndValidate binds request body and validates it, returning AppError on failure
func BindAndValidate(c *gin.Context, obj interface{}) *apperror.AppError {
	if err := c.ShouldBindJSON(obj); err != nil {
		return HandleValidationError(err)
	}
	return nil
}

// ==============================
// Pagination
// ==============================

// PaginationParams represents pagination parameters from request
type PaginationParams struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// PaginationMeta represents pagination metadata for response
type PaginationMeta struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	TotalPages  int   `json:"total_pages"`
	TotalItems  int64 `json:"total_items"`
	HasNext     bool  `json:"has_next"`
	HasPrev     bool  `json:"has_prev"`
}

// GetPaginationParams extracts and validates pagination parameters
func GetPaginationParams(c *gin.Context) PaginationParams {
	page := 1
	limit := 15

	if p, err := getQueryInt(c, "page"); err == nil && p > 0 {
		page = p
	}

	if l, err := getQueryInt(c, "limit"); err == nil && l > 0 {
		if l > 100 {
			l = 100 // Cap at 100 to prevent abuse
		}
		limit = l
	}

	offset := (page - 1) * limit

	return PaginationParams{
		Page:   page,
		Limit:  limit,
		Offset: offset,
	}
}

// GetPaginationMeta creates pagination metadata from total count
func GetPaginationMeta(total int64, params PaginationParams) PaginationMeta {
	totalPages := int(math.Ceil(float64(total) / float64(params.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return PaginationMeta{
		CurrentPage: params.Page,
		PerPage:     params.Limit,
		TotalPages:  totalPages,
		TotalItems:  total,
		HasNext:     params.Page < totalPages,
		HasPrev:     params.Page > 1,
	}
}

func getQueryInt(c *gin.Context, key string) (int, error) {
	str := c.Query(key)
	if str == "" {
		return 0, fmt.Errorf("query parameter not found: %s", key)
	}
	var result int
	if _, err := fmt.Sscanf(str, "%d", &result); err != nil {
		return 0, err
	}
	return result, nil
}

// ==============================
// String Helpers
// ==============================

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

// ==============================
// HTTP Status Helpers
// ==============================

// AbortWithAppError aborts the request with an AppError
func AbortWithAppError(c *gin.Context, err *apperror.AppError) {
	c.Abort()
	ResponseError(c, err)
}

// Created sends a 201 response
func Created(c *gin.Context, message string, data interface{}) {
	ResponseSuccess(c, http.StatusCreated, message, data)
}

// OK sends a 200 response
func OK(c *gin.Context, message string, data interface{}) {
	ResponseSuccess(c, http.StatusOK, message, data)
}

// NoContent sends a 204 response
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
