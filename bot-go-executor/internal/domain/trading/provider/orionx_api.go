package provider

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"orionx-executor/internal/config"
	"orionx-executor/internal/domain/trading/dto"
)

type Currency struct {
	Code  string `json:"code"`
	Units int    `json:"units"`
}

type Balance struct {
	Currency  Currency `json:"currency"`
	Available int64    `json:"availableBalance"`
}

type Order struct {
	ID     string `json:"_id"`
	Market struct {
		Code              string   `json:"code"`
		MainCurrency      Currency `json:"mainCurrency"`
		SecondaryCurrency Currency `json:"secondaryCurrency"`
	} `json:"market"`
	Type       string `json:"type"`
	Amount     int64  `json:"amount"`
	LimitPrice int64  `json:"limitPrice"`
	Status     string `json:"status"`
	CreatedAt  int64  `json:"createdAt"`
}

type MeResponse struct {
	Data struct {
		Me struct {
			Wallets []Balance `json:"wallets"`
		} `json:"me"`
		Orders struct {
			Items []Order `json:"items"`
		} `json:"orders"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type OrionxPrivateClient struct {
	APIKey     string
	SecretKey  string
	HTTPClient *http.Client
}

func NewOrionxPrivateClient(cs *config.ConfigService) *OrionxPrivateClient {
	return &OrionxPrivateClient{
		APIKey:    cs.GetApiKey(),
		SecretKey: cs.GetSecretKey(),
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *OrionxPrivateClient) sign(body []byte, timestamp int64) string {
	message := fmt.Sprintf("%d%s", timestamp, string(body))
	h := hmac.New(sha512.New, []byte(c.SecretKey))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *OrionxPrivateClient) GetBalances(ctx context.Context) ([]*dto.UserAsset, error) {
	query := `
		query {
		  me {
			wallets {
			  currency {
				code
				units
			  }
			  availableBalance
			}
		  }
		}
	`

	payload := map[string]interface{}{
		"query": query,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	timestamp := time.Now().Unix()
	signature := c.sign(bodyBytes, timestamp)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api2.orionx.com/graphql", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ORIONX-APIKEY", c.APIKey)
	req.Header.Set("X-ORIONX-TIMESTAMP", fmt.Sprintf("%d", timestamp))
	req.Header.Set("X-ORIONX-SIGNATURE", signature)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("private graphql request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result MeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}

	var assets []*dto.UserAsset
	now := time.Now()
	for _, b := range result.Data.Me.Wallets {
		units := b.Currency.Units
		if units == 0 && b.Currency.Code != "CLP" {
			units = 8
		}
		scale := math.Pow10(units)
		realAmount := float64(b.Available) / scale

		assets = append(assets, &dto.UserAsset{
			Currency:  b.Currency.Code,
			Amount:    realAmount,
			UpdatedAt: now,
		})
	}

	return assets, nil
}

func (c *OrionxPrivateClient) GetOpenOrders(ctx context.Context) ([]*dto.UserOrder, error) {
	query := `
		query {
		  orders(onlyOpen: true) {
			items {
			  _id
			  market {
				code
				mainCurrency {
				  units
				}
				secondaryCurrency {
				  units
				}
			  }
			  type
			  amount
			  limitPrice
			  status
			  createdAt
			}
		  }
		}
	`

	payload := map[string]interface{}{
		"query": query,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	timestamp := time.Now().Unix()
	signature := c.sign(bodyBytes, timestamp)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api2.orionx.com/graphql", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ORIONX-APIKEY", c.APIKey)
	req.Header.Set("X-ORIONX-TIMESTAMP", fmt.Sprintf("%d", timestamp))
	req.Header.Set("X-ORIONX-SIGNATURE", signature)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("private graphql request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result MeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}

	var orders []*dto.UserOrder
	for _, o := range result.Data.Orders.Items {
		units := o.Market.MainCurrency.Units
		if units == 0 {
			units = 8
		}
		scaleAmount := math.Pow10(units)
		realAmount := float64(o.Amount) / scaleAmount

		priceUnits := o.Market.SecondaryCurrency.Units
		if priceUnits == 0 {
			priceUnits = 0
		}
		scalePrice := math.Pow10(priceUnits)
		realLimitPrice := float64(o.LimitPrice) / scalePrice

		orders = append(orders, &dto.UserOrder{
			ID:         o.ID,
			Market:     o.Market.Code,
			Type:       o.Type,
			Amount:     realAmount,
			LimitPrice: realLimitPrice,
			Status:     o.Status,
			CreatedAt:  time.UnixMilli(o.CreatedAt),
		})
	}

	return orders, nil
}
