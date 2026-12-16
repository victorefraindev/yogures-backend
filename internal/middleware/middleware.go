package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}

func JWTAuthMiddleware(keyset jwk.Set) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Acepta Authorization: Bearer <token> (necesario cuando frontend y
		// backend están en dominios distintos) o la cookie `jwt` (fallback).
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			tokenString, _ = c.Cookie("jwt")
		}
		if tokenString == "" {
			c.JSON(401, gin.H{"error": "Missing authorization cookie"})
			c.Abort()
			return
		}

		token, err := jwt.Parse([]byte(tokenString),
			jwt.WithKeySet(keyset, jws.WithRequireKid(false)),
		)
		if err != nil {
			c.JSON(401, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		sub, ok := token.Subject()
		if !ok {
			c.JSON(401, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		var role string
		if err := token.Get("user_role", &role); err != nil {
			role = ""
		}

		c.Set("cookie_user", sub)
		c.Set("cookie_role", role)

		c.Next()
	}
}

// CanAccessResource devuelve true si el usuario autenticado es el dueño del
// recurso (mismo user_id) o tiene rol admin. Se usa para proteger lecturas
// que sirven a clientes y a admin por la misma ruta.
func CanAccessResource(c *gin.Context, ownerId string) bool {
	userId, _ := c.Get("cookie_user")
	role, _ := c.Get("cookie_role")
	if ownerId != "" && ownerId == userId {
		return true
	}
	return role == "admin"
}

func AdminRoleMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawRole, ok := c.Get("cookie_role")
		if !ok {
			c.JSON(403, gin.H{"error": "User role not found"})
			c.Abort()
			return
		}

		role, ok := rawRole.(string)
		if !ok || role != "admin" {
			c.JSON(403, gin.H{"error": "Forbidden: Insufficient role"})
			c.Abort()
			return
		}

		c.Next()
	}
}
