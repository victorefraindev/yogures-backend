package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lestrrat-go/jwx/v3/jwk"

	"yogurt-backend/internal/db"
	"yogurt-backend/internal/exchange_rate"
	"yogurt-backend/internal/middleware"
	"yogurt-backend/internal/notifications"
	"yogurt-backend/internal/order"
	"yogurt-backend/internal/order_detail"
	"yogurt-backend/internal/product"
	"yogurt-backend/internal/user"
)

func main() {
	// Si existe un archivo .env se carga; si no (contenedor/nube), los env
	// vienen del entorno. Los checks de DATABASE_URL y JWK validan después.
	_ = godotenv.Load()

	databaseUrl := os.Getenv("DATABASE_URL")

	if databaseUrl == "" {
		slog.Error("no DATABASE_URL provided")
		return
	}

	var jwkJSON jwk.Set
	var err error
	switch {
	case os.Getenv("JWK_CONTENT") != "":
		jwkJSON, err = jwk.Parse([]byte(os.Getenv("JWK_CONTENT")))
	case os.Getenv("JWK_PATH") != "":
		jwkJSON, err = jwk.ReadFile(os.Getenv("JWK_PATH"))
	default:
		slog.Error("no JWK_CONTENT or JWK_PATH provided")
		return
	}
	if err != nil {
		slog.Error("no jwk found", "error", err)
		return
	}

	ctx := context.Background()
	conn, err := db.NewPostgresPool(ctx, databaseUrl)
	if err != nil {
		slog.Error("error creating Postgres connection pool", "error", err)
		return
	}

	r := gin.Default()

	r.Use(middleware.SecurityHeadersMiddleware())

	clientOrigin := os.Getenv("CORS_ORIGIN_CLIENTES")
	if clientOrigin == "" {
		clientOrigin = "http://localhost:3000"
	}
	adminOrigin := os.Getenv("CORS_ORIGIN_ADMIN")
	if adminOrigin == "" {
		adminOrigin = "http://localhost:5173"
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{clientOrigin, adminOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	userStore := user.NewStoreUser(conn)
	userHandler := user.NewUserHandler(userStore)

	orderStore := order.NewStoreOrder(conn)
	notificationsStore := notifications.NewStoreNotifications(conn)
	productStore := product.NewStoreProduct(conn)
	orderHandler := order.NewOrderHandler(orderStore, notificationsStore, userStore, productStore)

	order_detailStore := order_detail.NewStoreOrderDetail(conn)
	order_detailHandler := order_detail.NewOrderDetailHandler(order_detailStore)

	productHandler := product.NewProductHandler(productStore)

	exchangeRateStore := exchange_rate.NewStoreExchangeRate(conn)
	exchangeRateHandler := exchange_rate.NewExchangeRateHandler(exchangeRateStore)

	notificationsHandler := notifications.NewNotificationsHandler(notificationsStore)

	clients := r.Group("/api/clientes")
	clients.Use(middleware.JWTAuthMiddleware(jwkJSON))
	{
		clients.POST("/auth/profile", userHandler.GetUserProfile)
		clients.PUT("/auth/profile", userHandler.EditUser)
		clients.GET("/order", orderHandler.GetUsersOrder)
		clients.GET("/order/:orderId", orderHandler.GetOrderById)
		clients.POST("/order", middleware.RateLimitMiddleware(5, 5), orderHandler.CreateOrder)
		clients.POST("/order/:orderId/paymentReceipt/", middleware.RateLimitMiddleware(10, 10), orderHandler.InsertReceiptImage)
		clients.GET("/order/:orderId/details", order_detailHandler.GetOrderDetails)
		clients.GET("/notifications", notificationsHandler.GetNotificationsById)
		clients.POST("/notifications", middleware.RateLimitMiddleware(5, 5), notificationsHandler.CreateNotificationToAdmin)
		clients.PUT("/notifications", notificationsHandler.UpdateNotifications)
	}

	admin := r.Group("/api/admin")
	admin.Use(middleware.JWTAuthMiddleware(jwkJSON), middleware.AdminRoleMiddleware())
	{
		admin.GET("/auth/verify-role", userHandler.VerifyUserRole)
		admin.GET("/users", userHandler.GetAllUsers)
		admin.GET("/orders", orderHandler.GetAllOrders)
		admin.GET("/orders/:orderId", orderHandler.GetOrderById)
		admin.GET("/orders/:orderId/details", order_detailHandler.GetOrderDetails)
		admin.PATCH("/orders/:orderId/status", orderHandler.UpdateOrderStatus)
		admin.GET("/client/:userId", userHandler.GetUserProfileById)
		admin.POST("/product", productHandler.CreateProduct)
		admin.PUT("/product/:productId", productHandler.UpdateProduct)
		admin.DELETE("/product/:productId", productHandler.DeleteProduct)
		admin.PATCH("/product/:productId/status", productHandler.UpdateProductStatus)
		admin.PATCH("/product/relatedProducts", productHandler.RelationateProducts)
		admin.GET("/notifications", notificationsHandler.GetAdminNotifications)
		admin.POST("/notifications", notificationsHandler.CreateNotificationToUser)
		admin.PUT("/notifications", notificationsHandler.UpdateAdminNotifications)
		admin.POST("/exchange-rate", exchangeRateHandler.RefreshExchangeRate)
	}

	r.GET("/api/products", productHandler.GetProducts)
	r.GET("/exchange-rate", exchangeRateHandler.GetExchangeRate)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := r.Run(":" + port); err != nil {
		slog.Error("error starting server", "error", err)
	}
}
