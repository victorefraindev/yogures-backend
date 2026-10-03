package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := RateLimitMiddleware(5, 5)

	engine := gin.New()
	engine.GET("/test", handler, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	ok := 0
	limited := 0
	for i := 0; i < 6; i++ {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		switch w.Code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			limited++
		}
	}

	if ok != 5 {
		t.Errorf("se esperaban 5 requests exitosas, se obtuvieron %d", ok)
	}
	if limited != 1 {
		t.Errorf("se esperaba 1 respuesta 429, se obtuvieron %d", limited)
	}
}