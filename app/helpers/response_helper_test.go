package helpers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGetPaginationParamsDefaults(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/test", nil)

	params := GetPaginationParams(c)

	if params.Page != 1 {
		t.Errorf("got page %d, want 1", params.Page)
	}
	if params.Limit != 15 {
		t.Errorf("got limit %d, want 15", params.Limit)
	}
	if params.Offset != 0 {
		t.Errorf("got offset %d, want 0", params.Offset)
	}
}

func TestGetPaginationParamsCustom(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/test?page=3&limit=20", nil)

	params := GetPaginationParams(c)

	if params.Page != 3 {
		t.Errorf("got page %d, want 3", params.Page)
	}
	if params.Limit != 20 {
		t.Errorf("got limit %d, want 20", params.Limit)
	}
	if params.Offset != 40 {
		t.Errorf("got offset %d, want 40", params.Offset)
	}
}

func TestGetPaginationParamsLimitCap(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/test?page=1&limit=500", nil)

	params := GetPaginationParams(c)

	// Should be capped at 100
	if params.Limit != 100 {
		t.Errorf("got limit %d, want 100 (capped)", params.Limit)
	}
}

func TestGetPaginationMeta(t *testing.T) {
	params := PaginationParams{Page: 2, Limit: 10, Offset: 10}
	meta := GetPaginationMeta(55, params)

	if meta.CurrentPage != 2 {
		t.Errorf("got current_page %d, want 2", meta.CurrentPage)
	}
	if meta.PerPage != 10 {
		t.Errorf("got per_page %d, want 10", meta.PerPage)
	}
	if meta.TotalPages != 6 {
		t.Errorf("got total_pages %d, want 6", meta.TotalPages)
	}
	if meta.TotalItems != 55 {
		t.Errorf("got total_items %d, want 55", meta.TotalItems)
	}
	if !meta.HasNext {
		t.Error("HasNext should be true")
	}
	if !meta.HasPrev {
		t.Error("HasPrev should be true")
	}
}

func TestGetPaginationMetaFirstPage(t *testing.T) {
	params := PaginationParams{Page: 1, Limit: 10, Offset: 0}
	meta := GetPaginationMeta(5, params)

	if meta.TotalPages != 1 {
		t.Errorf("got total_pages %d, want 1", meta.TotalPages)
	}
	if meta.HasNext {
		t.Error("HasNext should be false")
	}
	if meta.HasPrev {
		t.Error("HasPrev should be false")
	}
}

func TestGetPaginationMetaZeroItems(t *testing.T) {
	params := PaginationParams{Page: 1, Limit: 10, Offset: 0}
	meta := GetPaginationMeta(0, params)

	if meta.TotalPages != 1 {
		t.Errorf("got total_pages %d, want 1", meta.TotalPages)
	}
}

func TestResponseSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	ResponseSuccess(c, http.StatusOK, "success", map[string]string{"key": "value"})

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("response body is empty")
	}
}

func TestOK(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	OK(c, "all good", nil)

	if w.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", w.Code, http.StatusOK)
	}
}

func TestCreated(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Created(c, "created", map[string]int{"id": 1})

	if w.Code != http.StatusCreated {
		t.Errorf("got status %d, want %d", w.Code, http.StatusCreated)
	}
}

func TestNoContent(t *testing.T) {
	router := gin.New()
	router.GET("/test", func(c *gin.Context) {
		NoContent(c)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("got status %d, want %d", w.Code, http.StatusNoContent)
	}
}
