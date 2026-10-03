package middleware

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCanAccessResource(t *testing.T) {
	gin.SetMode(gin.TestMode)

	c, _ := gin.CreateTestContext(nil)
	c.Set("cookie_user", "user-1")
	c.Set("cookie_role", "")
	if !CanAccessResource(c, "user-1") {
		t.Error("el dueño debería poder acceder a su recurso")
	}

	c, _ = gin.CreateTestContext(nil)
	c.Set("cookie_user", "user-2")
	c.Set("cookie_role", "admin")
	if !CanAccessResource(c, "user-1") {
		t.Error("el admin debería poder acceder a cualquier recurso")
	}

	c, _ = gin.CreateTestContext(nil)
	c.Set("cookie_user", "user-2")
	c.Set("cookie_role", "")
	if CanAccessResource(c, "user-1") {
		t.Error("un usuario ajeno no debería acceder")
	}

	c, _ = gin.CreateTestContext(nil)
	if CanAccessResource(c, "user-1") {
		t.Error("sin identidad en el contexto no debería acceder")
	}
}