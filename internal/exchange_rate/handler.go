package exchange_rate

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const dolarApiURL = "https://ve.dolarapi.com/v1/dolares/oficial"
const autoRefreshInterval = 6 * time.Hour
const autoRefreshRetryBackoff = 5 * time.Minute

type ExchangeRateHandler struct {
	store           *StoreExchangeRate
	mu              sync.Mutex
	lastAutoRefresh time.Time
}

func NewExchangeRateHandler(store *StoreExchangeRate) *ExchangeRateHandler {
	return &ExchangeRateHandler{store: store}
}

func (h *ExchangeRateHandler) GetExchangeRate(c *gin.Context) {
	if h.shouldAutoRefresh() {
		payload, err := fetchOfficialDollar()
		if err != nil {
			slog.Warn("failed to refresh exchange rate from dolarapi", "error", err)
			h.markAutoRefreshFailed()
		} else if _, err := h.store.UpsertExchangeRate(c.Request.Context(), payload); err != nil {
			slog.Warn("failed to upsert exchange rate", "error", err)
			h.markAutoRefreshFailed()
		} else {
			h.markAutoRefreshSucceeded()
		}
	}

	exchangeRate, err := h.store.GetExchangeRate(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to retrieve exchange rate"})
		return
	}
	c.JSON(200, exchangeRate)
}

func (h *ExchangeRateHandler) RefreshExchangeRate(c *gin.Context) {
	payload, err := fetchOfficialDollar()
	if err != nil {
		slog.Error("failed to refresh exchange rate from dolarapi", "error", err)
		h.markAutoRefreshFailed()
		c.JSON(502, gin.H{"error": "Failed to fetch exchange rate from dolarapi"})
		return
	}

	inserted, err := h.store.UpsertExchangeRate(c.Request.Context(), payload)
	if err != nil {
		slog.Error("failed to upsert exchange rate", "error", err)
		h.markAutoRefreshFailed()
		c.JSON(500, gin.H{"error": "Failed to insert exchange rate"})
		return
	}
	h.markAutoRefreshSucceeded()

	message := "Exchange rate updated"
	if !inserted {
		message = "Exchange rate is already up to date"
	}
	c.JSON(200, gin.H{"inserted": inserted, "message": message})
}

func (h *ExchangeRateHandler) shouldAutoRefresh() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	return time.Since(h.lastAutoRefresh) >= autoRefreshInterval
}

func (h *ExchangeRateHandler) markAutoRefreshSucceeded() {
	h.mu.Lock()
	h.lastAutoRefresh = time.Now()
	h.mu.Unlock()
}

func (h *ExchangeRateHandler) markAutoRefreshFailed() {
	h.mu.Lock()
	h.lastAutoRefresh = time.Now().Add(-autoRefreshInterval + autoRefreshRetryBackoff)
	h.mu.Unlock()
}

func fetchOfficialDollar() (PayloadApi, error) {
	client := http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(dolarApiURL)
	if err != nil {
		return PayloadApi{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return PayloadApi{}, fmt.Errorf("unexpected status code from dolarapi: %d", resp.StatusCode)
	}

	return parseDolarApiResponse(resp.Body)
}

// parseDolarApiResponse decodifica la respuesta de dolarapi y devuelve el
// payload con los campos que interesan (promedio y fecha de actualización).
func parseDolarApiResponse(r io.Reader) (PayloadApi, error) {
	var apiResp DolarApiResponse
	if err := json.NewDecoder(r).Decode(&apiResp); err != nil {
		return PayloadApi{}, err
	}

	return PayloadApi{OfficialUsd: apiResp.Promedio, UpdateDate: apiResp.FechaActualizacion}, nil
}