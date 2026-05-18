package helpers

import (
	"fmt"
	"math"

	"github.com/gin-gonic/gin"
)

// PaginationParams represents pagination parameters from request
type PaginationParams struct {
	Page   int
	Limit  int
	Offset int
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

// GetPaginationParams extracts pagination parameters from the request
func GetPaginationParams(c *gin.Context) PaginationParams {
	page := 1
	limit := 15

	if p, err := GetQueryInt(c, "page"); err == nil && p > 0 {
		page = p
	}

	if l, err := GetQueryInt(c, "limit"); err == nil && l > 0 && l <= 100 {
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

// GetQueryInt retrieves a query parameter as integer
func GetQueryInt(c *gin.Context, key string) (int, error) {
	str := c.Query(key)
	if str == "" {
		return 0, &parseError{key: key}
	}
	var result int
	if _, err := fmt.Sscanf(str, "%d", &result); err != nil {
		return 0, err
	}
	return result, nil
}

type parseError struct {
	key string
}

func (e *parseError) Error() string {
	return "query parameter not found: " + e.key
}
