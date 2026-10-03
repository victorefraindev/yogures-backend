package notifications

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreNotifications struct {
	db *pgxpool.Pool
}

func NewStoreNotifications(db *pgxpool.Pool) *StoreNotifications {
	return &StoreNotifications{db: db}
}

func (s *StoreNotifications) GetNotificationsByUserId(ctx context.Context, user_id string) (*[]GetNotifications, error) {
	var notifications []GetNotifications
	rows, err := s.db.Query(ctx, "SELECT id, description, user_id, created_at, status FROM notifications WHERE user_id = $1", user_id)
	if err != nil {
		slog.Error("error retrieving notifications", "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var notification GetNotifications
		err := rows.Scan(&notification.Id, &notification.Description, &notification.User_id, &notification.Created_at, &notification.Status)
		if err != nil {
			slog.Error("error scanning notification", "error", err)
			return nil, err
		}
		notifications = append(notifications, notification)
	}

	if err := rows.Err(); err != nil {
		slog.Error("error iterating notifications", "error", err)
		return nil, err
	}

	return &notifications, nil
}

func (s *StoreNotifications) CreateNotificationsForUser(ctx context.Context, notif *PostNotifications) (string, error) {
	_, err := s.db.Exec(ctx, "INSERT INTO notifications (description, user_id) VALUES ($1, $2)", notif.Description, notif.User_id)
	if err != nil {
		slog.Error("error executing insert", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	return "Se creo con exito la notificacion", nil
}

func (s *StoreNotifications) CreateNotificationsForAdmin(ctx context.Context, notif *PostNotifications) (string, error) {
	var admin NotifacationIdentity
	row := s.db.QueryRow(ctx, "SELECT id FROM users WHERE role = $1", "admin")
	err := row.Scan(&admin.Admin_id)
	if err != nil {
		slog.Error("error retrieving admin", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	_, err = s.db.Exec(ctx, "INSERT INTO notifications (description, user_id) VALUES ($1, $2)", notif.Description, admin.Admin_id)
	if err != nil {
		slog.Error("error executing insert", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	return "Se creo con exito la notificacion", nil
}

func (s *StoreNotifications) UpdateStatusNotifications(ctx context.Context, user_id string) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE notifications SET status = $1 WHERE user_id = $2", true, user_id)
	if err != nil {
		slog.Error("error executing update", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	return "Se actualizo el estado de la notificacion con exito", nil
}
