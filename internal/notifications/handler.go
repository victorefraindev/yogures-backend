package notifications

import (
	"context"

	"github.com/gin-gonic/gin"
)

type NotificationsHandler struct {
	store *StoreNotifications
}

func NewNotificationsHandler(store *StoreNotifications) NotificationsHandler {
	return NotificationsHandler{store: store}
}

func (s *NotificationsHandler) GetNotificationsById(c *gin.Context) {
	cookieRaw, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(500, gin.H{"message": "No se encontro la cookie del usuario"})
		return
	}

	user_id, ok := cookieRaw.(string)
	if !ok {
		c.JSON(500, gin.H{"message": "No se pudo extraer la cookie del usuario"})
		return
	}

	notifications, err := s.store.GetNotificationsByUserId(context.Background(), user_id)
	if err != nil {
		c.JSON(500, gin.H{"message": "Fallo al ejecutar la query"})
		return
	}

	if len(*notifications) == 0 {
		c.JSON(200, []GetNotifications{})
		return
	}

	c.JSON(200, notifications)
}

func (s *NotificationsHandler) GetAdminNotifications(c *gin.Context) {
	notifications, err := s.store.GetAdminNotifications(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"message": "Fallo al ejecutar la query"})
		return
	}

	if len(*notifications) == 0 {
		c.JSON(200, []GetNotifications{})
		return
	}

	c.JSON(200, notifications)
}

func (s *NotificationsHandler) CreateNotificationToAdmin(c *gin.Context) {
	var notificationBody PostNotifications
	if err := c.ShouldBindJSON(&notificationBody); err != nil {
		c.JSON(400, gin.H{"message": "Cuerpo de la solicitud inválido"})
		return
	}

	message, err := s.store.CreateNotificationsForAdmin(context.Background(), &notificationBody)
	if err != nil {
		c.JSON(500, gin.H{"message": "Fallo al ejecutar la query"})
		return
	}

	c.JSON(200, gin.H{"message": message})
}

func (s *NotificationsHandler) CreateNotificationToUser(c *gin.Context) {
	var notificationBody PostNotifications
	if err := c.ShouldBindJSON(&notificationBody); err != nil {
		c.JSON(400, gin.H{"message": "Cuerpo de la solicitud inválido"})
		return
	}

	message, err := s.store.CreateNotificationsForUser(context.Background(), &notificationBody)
	if err != nil {
		c.JSON(500, gin.H{"message": "Fallo al ejecutar la query"})
		return
	}

	c.JSON(200, gin.H{"message": message})
}

func (s *NotificationsHandler) UpdateNotifications(c *gin.Context) {
	cookieRaw, ok := c.Get("cookie_user")
	if !ok {
		c.JSON(500, gin.H{"message": "No se encontro la cookie del usuario"})
		return
	}

	user_id, ok := cookieRaw.(string)
	if !ok {
		c.JSON(500, gin.H{"message": "No se pudo extraer la cookie del usuario"})
		return
	}

	message, err := s.store.UpdateStatusNotifications(context.Background(), user_id)
	if err != nil {
		c.JSON(500, gin.H{"message": "No se ejecuto la query con exito"})
		return
	}

	c.JSON(200, gin.H{"message": message})
}

func (s *NotificationsHandler) UpdateAdminNotifications(c *gin.Context) {
	message, err := s.store.UpdateAdminNotifications(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"message": "No se ejecuto la query con exito"})
		return
	}

	c.JSON(200, gin.H{"message": message})
}
