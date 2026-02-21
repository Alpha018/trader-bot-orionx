package private

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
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
		MainCurrency      Currency `json:"mainCurrency"`      // Base
		SecondaryCurrency Currency `json:"secondaryCurrency"` // Quote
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
		// Orders is paginated
		Orders struct {
			Items []Order `json:"items"`
		} `json:"orders"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type Client struct {
	APIKey     string
	SecretKey  string
	HTTPClient *http.Client
}

func NewPrivateClient(apiKey, secretKey string) *Client {
	return &Client{
		APIKey:    apiKey,
		SecretKey: secretKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) sign(body []byte, timestamp int64) string {
	message := fmt.Sprintf("%d%s", timestamp, string(body))
	h := hmac.New(sha512.New, []byte(c.SecretKey))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Client) GetBalances(ctx context.Context) ([]Balance, error) {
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

	return result.Data.Me.Wallets, nil
}

func (c *Client) GetOpenOrders(ctx context.Context) ([]Order, error) {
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

	return result.Data.Orders.Items, nil
}
