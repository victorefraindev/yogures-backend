package order_detail

type OrderDetail struct {
	ProductId string `json:"product_id"`
	OrderId string `json:"order_id"`
	Price float64 `json:"price"`
	Liters float64 `json:"liters"`
	Size string `json:"size"`
	Quantity int `json:"quantity"`
}