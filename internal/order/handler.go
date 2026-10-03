package order

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"yogurt-backend/internal/middleware"
	"yogurt-backend/internal/notifications"
	"yogurt-backend/internal/product"
	"yogurt-backend/internal/user"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type OrderHandler struct {
	store        *StoreOrder
	notifStore   *notifications.StoreNotifications
	userStore    *user.StoreUser
	productStore *product.StoreProduct
}

func NewOrderHandler(store *StoreOrder, notifStore *notifications.StoreNotifications, userStore *user.StoreUser, productStore *product.StoreProduct) *OrderHandler {
	return &OrderHandler{store: store, notifStore: notifStore, userStore: userStore, productStore: productStore}
}

func (h *OrderHandler) GetAllOrders(c *gin.Context) {
	orders, err := h.store.GetAllOrders(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve orders"})
		return
	}
	c.JSON(200, orders)
}

func (h *OrderHandler) GetUsersOrder(c *gin.Context) {
	value, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(400, gin.H{"error": "Failed to retrieve user ID"})
		return
	}

	userId, ok := value.(string)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	orders, err := h.store.GetUsersOrder(context.Background(), userId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve orders"})
		return
	}

	if len(*orders) == 0 {
		c.JSON(404, gin.H{"message": "No orders found for user"})
		return
	}
	c.JSON(200, orders)
}

func (h *OrderHandler) GetOrderById(c *gin.Context) {
	orderId := c.Param("orderId")
	order, err := h.store.GetOrderById(context.Background(), orderId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(404, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(500, gin.H{"error": "Failed to retrieve order"})
		return
	}

	if !middleware.CanAccessResource(c, order.UserId) {
		c.JSON(403, gin.H{"error": "Forbidden"})
		return
	}

	c.JSON(200, order)
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	value, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(400, gin.H{"error": "Failed to retrieve user ID"})
		return
	}

	userId, ok := value.(string)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	var requestBody CreateOrder
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	if err := validateDeliveryDate(requestBody.DeliveryDate); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	productIds := make([]string, 0, len(requestBody.Items))
	for _, item := range requestBody.Items {
		productIds = append(productIds, item.ProductId)
	}
	available, err := h.productStore.GetProductsByIds(context.Background(), productIds)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to validate products"})
		return
	}
	for _, item := range requestBody.Items {
		if status, ok := available[item.ProductId]; !ok || !status {
			c.JSON(400, gin.H{"error": "One or more products are unavailable or do not exist"})
			return
		}
	}

	message, err := h.store.CreateOrder(context.Background(), &requestBody, userId)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}

	if _, err := h.notifStore.CreateNotificationsForAdmin(context.Background(), &notifications.PostNotifications{
		Description: h.adminNotificationDescription(context.Background(), userId, message),
	}); err != nil {
		slog.Error("error notifying admin", "error", err)
	}

	c.JSON(200, gin.H{"message": message})
}

func (h *OrderHandler) adminNotificationDescription(ctx context.Context, userId string, orderId string) string {
	description := "Nuevo pedido #" + orderId
	profile, err := h.userStore.GetUserProfile(ctx, userId)
	if err != nil {
		return description
	}

	clientName := strings.TrimSpace(profile.Name + " " + profile.Lastname)
	if clientName == "" {
		return description
	}

	return description + " de " + clientName + " (" + profile.Email + ")"
}

func (h *OrderHandler) InsertReceiptImage(c *gin.Context) {
	value, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(400, gin.H{"error": "Failed to retrieve user ID"})
		return
	}

	userId, ok := value.(string)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	orderId := c.Param("orderId")
	var requestBody struct {
		ReceiptImg string `json:"receiptImg"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	message, err := h.store.InsertReceiptImage(context.Background(), orderId, userId, requestBody.ReceiptImg)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	orderId := c.Param("orderId")
	var requestBody UpdateOrder
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	message, err := h.store.UpdateOrderStatus(context.Background(), orderId, requestBody.Status)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}

	if order, err := h.store.GetOrderById(context.Background(), orderId); err == nil {
		if _, err := h.notifStore.CreateNotificationsForUser(context.Background(), &notifications.PostNotifications{
			Description: "Tu pedido #" + orderId + " fue " + requestBody.Status,
			User_id:     order.UserId,
		}); err != nil {
			slog.Error("error notifying user", "error", err)
		}
	}

	c.JSON(200, gin.H{"message": message})
}

// validateDeliveryDate valida que la fecha de entrega sea YYYY-MM-DD y no esté
// en el pasado (el mismo día se acepta).
func validateDeliveryDate(date string) error {
	deliveryDate, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return errors.New("invalid delivery date")
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if deliveryDate.Before(today) {
		return errors.New("delivery date cannot be in the past")
	}
	return nil
}
