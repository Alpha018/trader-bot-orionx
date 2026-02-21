package public

import (
	"encoding/json"
	"fmt"
	"orionx-marketdata/internal/domain/marketdata/events"
	"strings"
	"time"
)

// In Orionx WebSockets, payload arrives wrapped. 'Data' is a JSON string.
// Kratos log can be used in the caller, here we just return parsed structures.

// RawPusherEvent is the envelope
type RawPusherEvent struct {
	Event   string `json:"event"`
	Data    string `json:"data"` // JSON within string
	Channel string `json:"channel"`
}

// OrderBookData matches the internal JSON of orderbook events
type OrderBookData struct {
	Price  json.Number `json:"limitPrice"`
	Amount json.Number `json:"amount"`
}

// TradeData matches the internal JSON of trades events
type TradeData struct {
	ID        string      `json:"_id"`
	Price     json.Number `json:"price"`
	Amount    json.Number `json:"amount"`
	Timestamp int64       `json:"date"` // assuming ms
}

func ParseOrderBookMessage(market, eventAction, data string) (*events.OrderBookEvent, error) {
	var inner map[string]interface{}
	err := json.Unmarshal([]byte(data), &inner)
	if err != nil {
		return nil, fmt.Errorf("failed to parse inner json: %v", err)
	}

	val, ok := inner["node"]
	var targetData []byte
	if ok && val != nil {
		// nested inside "node"
		targetData, _ = json.Marshal(val)
	} else {
		// maybe directly the object depending on the specific event... we try the direct approach
		targetData = []byte(data)
	}

	var obData OrderBookData
	err = json.Unmarshal(targetData, &obData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse orderbook internal data: %v", err)
	}

	// Often "new" "updated" "deleted" has a side context somewhere. Wait, Orionx ws docs says limitPrice and amount, and whether it's bid/ask is usually determined by sell/buy
	// If it doesn't have it we might deduce it from another field. For safety, let's look for "sell"
	sell, _ := inner["sell"].(bool)
	side := "buy"
	if sell {
		side = "sell"
	}

	// If it was nested inside node, we can also check the node type
	if nodeMap, ok := val.(map[string]interface{}); ok {
		if s, ok := nodeMap["sell"].(bool); ok {
			if s {
				side = "sell"
			} else {
				side = "buy"
			}
		}
	}

	return &events.OrderBookEvent{
		Market: market,
		Action: eventAction,
		Side:   side,
		Price:  obData.Price.String(),
		Amount: obData.Amount.String(),
	}, nil
}

func ParseTradeMessage(market, data string) (*events.TradeEvent, error) {
	// Usually trades come inside a node { node: { _id, price, amount, date } }
	var inner map[string]interface{}
	err := json.Unmarshal([]byte(data), &inner)
	if err != nil {
		return nil, err
	}

	targetData := []byte(data)
	val, ok := inner["node"]
	if ok && val != nil {
		targetData, _ = json.Marshal(val)
	}

	var td TradeData
	err = json.Unmarshal(targetData, &td)
	if err != nil {
		return nil, err
	}

	ts := td.Timestamp
	if ts == 0 {
		ts = time.Now().UnixNano() / 1e6
	}

	sell, _ := inner["sell"].(bool)
	if nodeMap, ok := val.(map[string]interface{}); ok {
		if s, ok := nodeMap["sell"].(bool); ok {
			sell = s
		}
	}

	side := "buy"
	if sell {
		side = "sell"
	}

	priceF, _ := td.Price.Float64()
	amountF, _ := td.Amount.Float64()

	return &events.TradeEvent{
		Market:    market,
		TradeID:   td.ID,
		Side:      side,
		Price:     priceF,
		Amount:    amountF,
		Timestamp: ts,
	}, nil
}

func ExtractMarketFromChannel(channel, prefix, suffix string) string {
	// prod-BTCCLP-orderBook -> BTCCLP
	ch := strings.TrimPrefix(channel, prefix)
	return strings.TrimSuffix(ch, suffix)
}
