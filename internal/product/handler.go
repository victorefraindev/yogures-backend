package product

import (
	"context"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	store *StoreProduct
}

func NewProductHandler(store *StoreProduct) *ProductHandler {
	return &ProductHandler{store: store}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	products, err := h.store.GetProducts(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve products"})
		return
	}
	c.JSON(200, products)
}

func (h *ProductHandler) GetProductById(c *gin.Context) {
	productId := c.Param("productId")
	product, err := h.store.GetProductById(context.Background(), productId)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve product"})
		return
	}
	if product == nil {
		c.JSON(404, gin.H{"message": "Product not found"})
		return
	}
	c.JSON(200, product)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	message, err := h.store.CreateProduct(context.Background(), &product)

	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(201, gin.H{"message": message})
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	var product Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	productId := c.Param("productId")
	message, err := h.store.UpdateProduct(context.Background(), &product, productId)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}


func (h *ProductHandler) RelationateProducts(c *gin.Context) {
	var relationProducts RelationateProduct
	if err := c.ShouldBindJSON(&relationProducts); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	message, err := h.store.RelationateProducts(context.Background(), &relationProducts)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productId := c.Param("productId")
	message, err := h.store.DeleteProduct(context.Background(), productId)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}

func (h *ProductHandler) UpdateProductStatus(c *gin.Context) {
	productId := c.Param("productId")
	var requestBody struct {
		Status bool `json:"status"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	message, err := h.store.UpdateProductStatus(context.Background(), productId, requestBody.Status)
	if err != nil {
		c.JSON(500, gin.H{"error": message})
		return
	}
	c.JSON(200, gin.H{"message": message})
}