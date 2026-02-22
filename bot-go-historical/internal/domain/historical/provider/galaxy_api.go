package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"orionx-historical/internal/config"
	"orionx-historical/internal/domain/historical/dto"
)

type GalaxyAPI struct {
	HTTPClient *http.Client
	cs         *config.ConfigService
}

func NewGalaxyAPI(cs *config.ConfigService) *GalaxyAPI {
	return &GalaxyAPI{
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cs: cs,
	}
}

func (c *GalaxyAPI) sendRequest(ctx context.Context, url string, payload interface{}, headers map[string]string) ([]byte, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("api request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	return io.ReadAll(resp.Body)
}

func (c *GalaxyAPI) GetMarketCandles(ctx context.Context, marketCode string, countBack int) ([]dto.GalaxyCandle, error) {
	payload := map[string]interface{}{
		"symbol":      marketCode,
		"timeUnit":    "minute",
		"timePeriods": 1,
		"countBack":   countBack,
	}

	headers := map[string]string{
		"User-Agent": c.cs.GetDefaultUserAgent(),
	}

	respBytes, err := c.sendRequest(ctx, c.cs.GetGalaxyTradesURL(), payload, headers)
	if err != nil {
		return nil, err
	}

	var result []dto.GalaxyCandle
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *GalaxyAPI) GetMarketTrades(ctx context.Context, marketCode string, limit int) ([]dto.GalaxyTrade, error) {
	query := fmt.Sprintf(`{"query":"query{marketTradeHistory(marketCode:\"%s\"){_id date price amount}}"}`, marketCode)

	payload := map[string]string{"query": query}

	headers := map[string]string{
		"origin":      c.cs.GetDefaultOrigin(),
		"fingerprint": c.cs.GetDefaultFingerprint(),
	}

	respBytes, err := c.sendRequest(ctx, c.cs.GetOrionxGraphQLURL(), payload, headers)
	if err != nil {
		return nil, err
	}

	var result dto.MarketTradeHistoryResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, err
	}
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}

	var trades []dto.GalaxyTrade
	for _, t := range result.Data.MarketTradeHistory {
		trades = append(trades, dto.GalaxyTrade{
			ID:     t.ID,
			Time:   t.Date,
			Price:  t.Price,
			Amount: t.Amount,
		})
	}

	return trades, nil
}
