package order

import (
	"testing"
	"time"
)

func TestValidateDeliveryDate(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	future := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	past := time.Now().Add(-24 * time.Hour).Format("2006-01-02")

	if err := validateDeliveryDate(future); err != nil {
		t.Errorf("una fecha futura no debería fallar: %v", err)
	}
	if err := validateDeliveryDate(today); err != nil {
		t.Errorf("la fecha de hoy no debería fallar: %v", err)
	}
	if err := validateDeliveryDate(past); err == nil {
		t.Error("una fecha pasada debería fallar")
	}
	if err := validateDeliveryDate("2026-13-99"); err == nil {
		t.Error("un formato inválido debería fallar")
	}
	if err := validateDeliveryDate(""); err == nil {
		t.Error("una fecha vacía debería fallar")
	}
}