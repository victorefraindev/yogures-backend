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

func (s *StoreNotifications) queryNotifications(ctx context.Context, query string, args ...any) (*[]GetNotifications, error) {
	var notifications []GetNotifications
	rows, err := s.db.Query(ctx, query, args...)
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

// GetNotificationsByUserId devuelve solo las notificaciones dirigidas al
// cliente (audience = 'client'), nunca las notificaciones internas del admin.
func (s *StoreNotifications) GetNotificationsByUserId(ctx context.Context, user_id string) (*[]GetNotifications, error) {
	return s.queryNotifications(ctx,
		"SELECT id, description, user_id, created_at, status FROM notifications WHERE user_id = $1 AND audience = 'client'",
		user_id,
	)
}

// GetAdminNotifications devuelve las notificaciones dirigidas al panel admin,
// independientemente de qué usuario admin figure como destinatario.
func (s *StoreNotifications) GetAdminNotifications(ctx context.Context) (*[]GetNotifications, error) {
	return s.queryNotifications(ctx,
		"SELECT id, description, user_id, created_at, status FROM notifications WHERE audience = 'admin'",
	)
}

func (s *StoreNotifications) CreateNotificationsForUser(ctx context.Context, notif *PostNotifications) (string, error) {
	_, err := s.db.Exec(ctx, "INSERT INTO notifications (description, user_id, audience) VALUES ($1, $2, 'client')", notif.Description, notif.User_id)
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

	_, err = s.db.Exec(ctx, "INSERT INTO notifications (description, user_id, audience) VALUES ($1, $2, 'admin')", notif.Description, admin.Admin_id)
	if err != nil {
		slog.Error("error executing insert", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	return "Se creo con exito la notificacion", nil
}

func (s *StoreNotifications) UpdateStatusNotifications(ctx context.Context, user_id string) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE notifications SET status = $1 WHERE user_id = $2 AND audience = 'client'", true, user_id)
	if err != nil {
		slog.Error("error executing update", "error", err)
		return "Fallo al intentar crear la notificacion", err
	}

	return "Se actualizo el estado de la notificacion con exito", nil
}

func (s *StoreNotifications) UpdateAdminNotifications(ctx context.Context) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE notifications SET status = $1 WHERE audience = 'admin'", true)
	if err != nil {
		slog.Error("error executing update", "error", err)
		return "Fallo al intentar actualizar las notificaciones", err
	}

	return "Se actualizo el estado de la notificacion con exito", nil
}
