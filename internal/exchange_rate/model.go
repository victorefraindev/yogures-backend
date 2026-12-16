package exchange_rate

import "time"

type ExchangeRate struct {
	Id              string     `json:"id"`
	ExchangeRateBCV float64    `json:"exchange_rate_bcv"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdateDate      *time.Time `json:"update_date"`
}

type PayloadApi struct {
	OfficialUsd float64
	UpdateDate  time.Time
}

type DolarApiResponse struct {
	Promedio           float64   `json:"promedio"`
	FechaActualizacion time.Time `json:"fechaActualizacion"`
}
