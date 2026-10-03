package user

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreUser struct {
	db *pgxpool.Pool
}

func NewStoreUser(db *pgxpool.Pool) *StoreUser {
	return &StoreUser{db: db}
}

func (s *StoreUser) GetUserProfile(ctx context.Context, userId string) (*User, error) {
	var user User

	row := s.db.QueryRow(ctx, "SELECT name, email, phone, lastname, role FROM users WHERE id=$1", userId)
	err := row.Scan(&user.Name, &user.Email, &user.Phone, &user.Lastname, &user.Role)
	if err != nil {
		slog.Error("error scanning row", "error", err)
		return nil, err
	}
	return &user, nil
}

func (s *StoreUser) GetAllUsers(ctx context.Context) (*[]User, error) {
	var users []User
	rows, err := s.db.Query(ctx, "SELECT id, name, email, phone, lastname, role FROM users WHERE role = $1", "client")
	if err != nil {
		slog.Error("error executing query", "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(&user.Id, &user.Name, &user.Email, &user.Phone, &user.Lastname, &user.Role)
		if err != nil {
			slog.Error("error scanning row", "error", err)
			return nil, err
		}
		users = append(users, user)
	}
	return &users, nil
}

func (s *StoreUser) EditUser(ctx context.Context, user *User, userId string) (message string, err error) {
	tags, err := s.db.Exec(ctx, "UPDATE users SET name=$1, email=$2, phone=$3, lastname=$4 WHERE id=$5", user.Name, user.Email, user.Phone, user.Lastname, userId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating user", err
	}
	slog.Info("updated row(s) in users table", "rows", tags.RowsAffected())
	return "User updated successfully", nil
}

func (s *StoreUser) VerifyUserRole(ctx context.Context, userId string) (string, error) {
	var role string
	row := s.db.QueryRow(ctx, "SELECT role FROM users WHERE id=$1", userId)
	err := row.Scan(&role)
	if err != nil {
		slog.Error("error scanning row", "error", err)
		return "", err
	}
	return role, nil
}
