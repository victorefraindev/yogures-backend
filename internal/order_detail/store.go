package order_detail

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreOrderDetail struct {
	db *pgxpool.Pool
}

func NewStoreOrderDetail(db *pgxpool.Pool) *StoreOrderDetail {
	return &StoreOrderDetail{db: db}
}

func (s *StoreOrderDetail) GetOrderOwner(ctx context.Context, orderId string) (string, error) {
	var userId string
	err := s.db.QueryRow(ctx, "SELECT user_id FROM orders WHERE id=$1", orderId).Scan(&userId)
	if err != nil {
		slog.Error("error retrieving order owner", "error", err)
		return "", err
	}
	return userId, nil
}

func (s *StoreOrderDetail) GetOrderDetails(ctx context.Context, orderId string) (*[]OrderDetail, error) {
	var orderDetails []OrderDetail
	rows, err := s.db.Query(ctx, "SELECT products_id, price, liters, quantity FROM orders_details WHERE order_id=$1", orderId)
	if err != nil {
		slog.Error("error querying order details", "error", err)
		return nil, err
	}

	for rows.Next() {
		var orderDetail OrderDetail
		err := rows.Scan(&orderDetail.ProductId, &orderDetail.Price, &orderDetail.Liters, &orderDetail.Quantity)
		if err != nil {
			slog.Error("error scanning row", "error", err)
			return nil, err
		}
		orderDetails = append(orderDetails, orderDetail)
	}
	return &orderDetails, nil
}
