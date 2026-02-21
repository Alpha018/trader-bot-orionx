package public

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

// MarketStatsResponse represents the GraphQL response for market candles
type MarketStatsResponse struct {
	Data struct {
		MarketStats []struct {
			ID       string  `json:"_id"`
			Open     float64 `json:"open"`
			Close    float64 `json:"close"`
			High     float64 `json:"high"`
			Low      float64 `json:"low"`
			Volume   float64 `json:"volume"`
			FromDate int64   `json:"fromDate"`
			ToDate   int64   `json:"toDate"`
		} `json:"marketStats"`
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

func newUTLSClient() *http.Client {
	tr := &http.Transport{
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			tcpConn, err := net.Dial(network, addr)
			if err != nil {
				return nil, err
			}
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				host = addr
			}
			uTlsConn := utls.UClient(tcpConn, &utls.Config{ServerName: host}, utls.HelloChrome_120)
			if err := uTlsConn.HandshakeContext(ctx); err != nil {
				return nil, err
			}
			return uTlsConn, nil
		},
	}
	_ = http2.ConfigureTransport(tr)

	return &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}
}

func NewGraphQLClient(apiKey, secretKey string) *Client {
	return &Client{
		APIKey:     apiKey,
		SecretKey:  secretKey,
		HTTPClient: newUTLSClient(),
	}
}

// GetMarketCandles fetches historical OHLC data with interval m1
func (c *Client) GetMarketCandles(ctx context.Context, marketCode string, limit int) (*MarketStatsResponse, error) {
	query := `
		query getMarketCandles($marketCode: String, $limit: Int) {
		  marketStats(marketCode: $marketCode, aggregation: m1, limit: $limit) {
			_id
			open
			close
			high
			low
			volume
			fromDate
			toDate
		  }
		}
	`

	variables := map[string]interface{}{
		"marketCode": marketCode,
		"limit":      limit,
	}

	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.orionx.com/graphql", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,es;q=0.8")
	req.Header.Set("Referer", "https://orionx.com/")
	req.Header.Set("Origin", "https://orionx.com")
	// Orionx GraphQL endpoints don't strictly require Fingerprint for public queries, but API headers might be needed
	if c.APIKey != "" {
		req.Header.Set("X-ORIONX-APIKEY", c.APIKey)
		// Usually a signature is needed for private queries, for now this is public data, it works without full signature
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("graphql request failed with status: %d, body: %s", resp.StatusCode, string(respBody))
	}

	var result MarketStatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}

	return &result, nil
}
