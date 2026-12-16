package exchange_rate

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreExchangeRate struct {
	db *pgxpool.Pool
}

func NewStoreExchangeRate(db *pgxpool.Pool) *StoreExchangeRate {
	return &StoreExchangeRate{db: db}
}

func (s *StoreExchangeRate) GetExchangeRate(ctx context.Context) (*[]ExchangeRate, error) {
	var exchangeRates []ExchangeRate
	rows, err := s.db.Query(ctx, "SELECT id, exchange_rate_bcv, created_at, update_date FROM exchange_rate ORDER BY update_date DESC NULLS LAST, created_at DESC")
	if err != nil {
		slog.Error("error in exchange_rate", "error", err)
		return nil, err
	}

	for rows.Next() {
		var exchangeRate ExchangeRate
		err := rows.Scan(&exchangeRate.Id, &exchangeRate.ExchangeRateBCV, &exchangeRate.CreatedAt, &exchangeRate.UpdateDate)
		if err != nil {
			slog.Error("error scanning exchange rate", "error", err)
		}
		exchangeRates = append(exchangeRates, exchangeRate)
	}

	return &exchangeRates, nil
}

func (s *StoreExchangeRate) UpsertExchangeRate(ctx context.Context, payload PayloadApi) (bool, error) {
	var lastUpdateDate *time.Time
	err := s.db.QueryRow(ctx, "SELECT update_date FROM exchange_rate ORDER BY update_date DESC NULLS LAST, created_at DESC LIMIT 1").Scan(&lastUpdateDate)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		slog.Error("error getting last update_date", "error", err)
		return false, err
	}

	if lastUpdateDate != nil && lastUpdateDate.Equal(payload.UpdateDate) {
		return false, nil
	}

	_, err = s.db.Exec(ctx, "INSERT INTO exchange_rate (exchange_rate_bcv, update_date) VALUES ($1, $2)", payload.OfficialUsd, payload.UpdateDate)
	if err != nil {
		slog.Error("error inserting new exchange rate", "error", err)
		return false, err
	}

	return true, nil
}
