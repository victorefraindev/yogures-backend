package middleware

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBearerToken(t *testing.T) {
	if got := bearerToken("Bearer abc.def.ghi"); got != "abc.def.ghi" {
		t.Errorf("bearerToken(Bearer abc.def.ghi) = %q", got)
	}
	if got := bearerToken("bearer abc"); got != "abc" {
		t.Errorf("debería aceptar el prefijo en minúsculas, got %q", got)
	}
	if got := bearerToken("Basic abc"); got != "" {
		t.Errorf("no debería aceptar esquemas que no sean Bearer, got %q", got)
	}
	if got := bearerToken(""); got != "" {
		t.Errorf("header vacío debería devolver cadena vacía, got %q", got)
	}
}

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
