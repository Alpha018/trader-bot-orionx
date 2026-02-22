package provider

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"orionx-marketdata/internal/domain/marketdata/dto"
)

func ParseOrderBookMessage(market, eventAction, data string) (*dto.OrderBookEvent, error) {
	var inner map[string]interface{}
	err := json.Unmarshal([]byte(data), &inner)
	if err != nil {
		return nil, fmt.Errorf("failed to parse inner json: %v", err)
	}

	val, ok := inner["node"]
	var targetData []byte
	if ok && val != nil {
		targetData, _ = json.Marshal(val)
	} else {
		targetData = []byte(data)
	}

	var obData dto.OrderBookData
	err = json.Unmarshal(targetData, &obData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse orderbook internal data: %v", err)
	}

	sell, _ := inner["sell"].(bool)
	side := "buy"
	if sell {
		side = "sell"
	}

	if nodeMap, ok := val.(map[string]interface{}); ok {
		if s, ok := nodeMap["sell"].(bool); ok {
			if s {
				side = "sell"
			} else {
				side = "buy"
			}
		}
	}

	return &dto.OrderBookEvent{
		Market: market,
		Action: eventAction,
		Side:   side,
		Price:  obData.Price.String(),
		Amount: obData.Amount.String(),
	}, nil
}

func ParseTradeMessage(market, data string) (*dto.TradeEvent, error) {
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

	var td dto.TradeData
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

	return &dto.TradeEvent{
		Market:    market,
		TradeID:   td.ID,
		Side:      side,
		Price:     priceF,
		Amount:    amountF,
		Timestamp: ts,
	}, nil
}

func ExtractMarketFromChannel(channel, prefix, suffix string) string {
	ch := strings.TrimPrefix(channel, prefix)
	return strings.TrimSuffix(ch, suffix)
}
