package order

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreOrder struct {
	db *pgxpool.Pool
}

func NewStoreOrder(db *pgxpool.Pool) *StoreOrder {
	return &StoreOrder{db: db}
}

func (s *StoreOrder) GetAllOrders(ctx context.Context) (*[]Order, error) {
	var orders []Order
	rows, err := s.db.Query(ctx, "SELECT id, status, payment_receipt_img, direction, delivery_date, created_at, user_id FROM orders")
	if err != nil {
		slog.Error("error executing query", "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var order Order
		err := rows.Scan(&order.Id, &order.Status, &order.ReceiptImg, &order.Direction, &order.DeliveryDate, &order.CreatedAt, &order.UserId)
		if err != nil {
			slog.Error("error scanning row", "error", err)
			return nil, err
		}
		orders = append(orders, order)
	}
	return &orders, nil
}

func (s *StoreOrder) GetUsersOrder(ctx context.Context, userId string) (*[]Order, error) {
	var orders []Order
	rows, err := s.db.Query(ctx, "SELECT id, status, payment_receipt_img, direction, delivery_date, created_at, user_id FROM orders WHERE user_id=$1", userId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return nil, err
	}

	for rows.Next() {
		var order Order
		err := rows.Scan(&order.Id, &order.Status, &order.ReceiptImg, &order.Direction, &order.DeliveryDate, &order.CreatedAt, &order.UserId)
		if err != nil {
			slog.Error("error scanning row", "error", err)
			return nil, err
		}
		orders = append(orders, order)
	}

	if len(orders) == 0 {
		slog.Info("no orders found for user", "user_id", userId)
		return &orders, nil
	}

	return &orders, nil
}

func (s *StoreOrder) GetOrderById(ctx context.Context, orderId string) (*Order, error) {
	var order Order
	err := s.db.QueryRow(ctx, "SELECT id, status, payment_receipt_img, direction, delivery_date, created_at, user_id FROM orders WHERE id=$1", orderId).Scan(&order.Id, &order.Status, &order.ReceiptImg, &order.Direction, &order.DeliveryDate, &order.CreatedAt, &order.UserId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return nil, err
	}

	return &order, nil
}

func (s *StoreOrder) InsertReceiptImage(ctx context.Context, orderId string, userId string, receiptImg string) (message string, err error) {
	tags, err := s.db.Exec(ctx, "UPDATE orders SET payment_receipt_img=$1 WHERE id=$2 AND user_id=$3", receiptImg, orderId, userId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating receipt image", err
	}
	slog.Info("updated row(s) in orders table", "rows", tags.RowsAffected())
	return "Receipt image updated successfully", nil
}

func (s *StoreOrder) UpdateOrderStatus(ctx context.Context, orderId string, status string) (message string, err error) {
	tags, err := s.db.Exec(ctx, "UPDATE orders SET status=$1 WHERE id=$2", status, orderId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating order status", err
	}
	slog.Info("updated row(s) in orders table", "rows", tags.RowsAffected())
	return "Order status updated successfully", nil
}

func (s *StoreOrder) CreateOrder(ctx context.Context, orderHeader *CreateOrder, userId string) (message string, err error) {
	var result string
	err = s.db.QueryRow(ctx, "SELECT func_create_order($1, $2, $3, $4)", userId, orderHeader.Direction, orderHeader.DeliveryDate, orderHeader.Items).Scan(&result)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error creating order", err
	}

	return result, nil
}
