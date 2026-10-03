package exchange_rate

import (
	"strings"
	"testing"
	"time"
)

func TestParseDolarApiResponse(t *testing.T) {
	body := `{
		"moneda": "USD",
		"fuente": "oficial",
		"nombre": "Dólar",
		"compra": null,
		"venta": null,
		"promedio": 855.6625,
		"fechaActualizacion": "2026-09-25T00:00:00-04:00"
	}`

	payload, err := parseDolarApiResponse(strings.NewReader(body))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if payload.OfficialUsd != 855.6625 {
		t.Errorf("OfficialUsd = %v, se esperaba 855.6625", payload.OfficialUsd)
	}

	expected, _ := time.Parse(time.RFC3339, "2026-09-25T00:00:00-04:00")
	if !payload.UpdateDate.Equal(expected) {
		t.Errorf("UpdateDate = %v, se esperaba %v", payload.UpdateDate, expected)
	}
}

func TestParseDolarApiResponseInvalidJSON(t *testing.T) {
	if _, err := parseDolarApiResponse(strings.NewReader("no-es-json")); err == nil {
		t.Error("se esperaba un error con JSON inválido")
	}
}

func TestThrottleState(t *testing.T) {
	h := NewExchangeRateHandler(nil)

	if !h.shouldAutoRefresh() {
		t.Error("al inicio debería permitir el refresco automático")
	}

	h.markAutoRefreshSucceeded()
	if h.shouldAutoRefresh() {
		t.Error("tras un éxito no debería refrescar hasta pasadas las 6h")
	}

	h.markAutoRefreshFailed()
	if h.shouldAutoRefresh() {
		t.Error("tras un fallo no debería reintentar de inmediato (backoff de 5 min)")
	}
}