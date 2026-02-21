package public

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GalaxyCandle represents the raw data structure returned by trades.galaxy.orionx.com
type GalaxyCandle struct {
	ID     string `json:"_id"`
	Open   string `json:"open"`
	High   string `json:"high"`
	Low    string `json:"low"`
	Close  string `json:"close"`
	Volume string `json:"volume"`
	Time   int64  `json:"time"`
}

// GalaxyTrade represents the raw data structure for historical trades
type GalaxyTrade struct {
	ID     string  `json:"_id"`
	Price  float64 `json:"price"`  // Changed from string to float64
	Amount float64 `json:"amount"` // Changed from string to float64
	Time   int64   `json:"date"`
	Sell   bool    `json:"sell"`
}

type RestClient struct {
	HTTPClient *http.Client
}

func NewRestClient() *RestClient {
	return &RestClient{
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetMarketCandles fetches historical OHLC data from Galaxy API (No TLS block)
func (c *RestClient) GetMarketCandles(ctx context.Context, marketCode string, countBack int) ([]GalaxyCandle, error) {
	payload := map[string]interface{}{
		"symbol":      marketCode,
		"timeUnit":    "minute",
		"timePeriods": 1,
		"countBack":   countBack,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://trades.galaxy.orionx.com/trades", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	// Usamos un User-Agent estándar, Galaxy no es tan estricto como api.orionx.com
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("galaxy api request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result []GalaxyCandle
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// MarketTradeHistoryResponse represents the GraphQL response for historical trades
type MarketTradeHistoryResponse struct {
	Data struct {
		MarketTradeHistory []struct {
			ID     string  `json:"_id"`
			Date   int64   `json:"date"`
			Price  float64 `json:"price"`
			Amount float64 `json:"amount"`
		} `json:"marketTradeHistory"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// GetMarketTrades fetches historical raw trades for backfilling using OrionX GraphQL
func (c *RestClient) GetMarketTrades(ctx context.Context, marketCode string, limit int) ([]GalaxyTrade, error) {
	// Note: API only returns the last 100 trades, limit parameter is ignored by OrionX GraphQL
	url := "https://api2.orionx.com/graphql"
	query := fmt.Sprintf(`{"query":"query{marketTradeHistory(marketCode:\"%s\"){_id date price amount}}"}`, marketCode)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer([]byte(query)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("origin", "https://orionx.com")
	req.Header.Set("fingerprint", "1234")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("galaxy api trades request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result MarketTradeHistoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}

	var trades []GalaxyTrade
	for _, t := range result.Data.MarketTradeHistory {
		trades = append(trades, GalaxyTrade{
			ID:     t.ID,
			Time:   t.Date,
			Price:  t.Price,
			Amount: t.Amount,
		})
	}

	return trades, nil
}
