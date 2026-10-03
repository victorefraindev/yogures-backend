package order

import (
	"time"
)

type Order struct {
	Id           string `json:"id"`
	UserId       string `json:"user_id"`
	Status       string `json:"status"`
	Direction    string `json:"direction"`
	ReceiptImg   string `json:"receipt_img"`
	DeliveryDate time.Time `json:"delivery_date"`
	CreatedAt    time.Time `json:"created_at"`
}

type UpdateOrder struct {
	Status string `json:"status" binding:"required"`
}

type CreateOrder struct {
	Direction    string            `json:"direction" binding:"required,max=200"`
	DeliveryDate string            `json:"delivery_date" binding:"required"`
	Items        []CreateOrderJSOB `json:"items" binding:"required,min=1,dive"`
}

type CreateOrderJSOB struct {
	ProductId string `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,gt=0,lte=100"`
}
