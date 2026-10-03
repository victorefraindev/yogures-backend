package user

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	store *StoreUser
}

func NewUserHandler(store *StoreUser) *UserHandler {
	return &UserHandler{store: store}
}

func (h *UserHandler) GetUserProfile(c *gin.Context) {
	value, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		slog.Error("failed to get user ID from context")
		return
	}

	userId, ok := value.(string)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		slog.Error("invalid user ID")
		return
	}

	user, err := h.store.GetUserProfile(context.Background(), userId)
	if err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		slog.Error("user not found", "error", err)
		return
	}
	c.JSON(200, user)
}

func TestToken(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Token is valid"})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.store.GetAllUsers(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve users"})
		return
	}
	c.JSON(200, users)
}

func (h *UserHandler) EditUser(c *gin.Context) {
	var user User
	value, ok := c.Get("cookie_user")

	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		slog.Error("failed to get user ID from context")
		return
	}

	userId, ok := value.(string)

	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	message, err := h.store.EditUser(context.Background(), &user, userId)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}

func (h *UserHandler) VerifyUserRole(c *gin.Context) {
	value, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		slog.Error("failed to get user ID from context")
		return
	}
	userId, ok := value.(string)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	role, err := h.store.VerifyUserRole(context.Background(), userId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to verify user role"})
		return
	}
	c.JSON(200, gin.H{"role": role})
}

func (h *UserHandler) GetUserProfileById(c *gin.Context) {
	userId := c.Param("userId")
	user, err := h.store.GetUserProfile(context.Background(), userId)
	if err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}
	c.JSON(200, user)
}
