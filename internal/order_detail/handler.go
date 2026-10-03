package order_detail

import (
	"context"
	"errors"

	"yogurt-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type OrderDetailHandler struct {
	store *StoreOrderDetail
}

func NewOrderDetailHandler(store *StoreOrderDetail) *OrderDetailHandler {
	return &OrderDetailHandler{store: store}
}

func (h *OrderDetailHandler) GetOrderDetails(c *gin.Context) {
	orderId := c.Param("orderId")

	ownerId, err := h.store.GetOrderOwner(context.Background(), orderId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(404, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Failed to retrieve order details"})
		return
	}

	if !middleware.CanAccessResource(c, ownerId) {
		c.JSON(403, gin.H{"error": "Forbidden"})
		return
	}

	orderDetails, err := h.store.GetOrderDetails(context.Background(), orderId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve order details"})
		return
	}
	if len(*orderDetails) == 0 {
		c.JSON(404, gin.H{"message": "No order details found for order"})
		return
	}
	c.JSON(200, orderDetails)
}