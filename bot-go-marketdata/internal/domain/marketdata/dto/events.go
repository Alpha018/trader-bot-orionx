package dto

import "encoding/json"

type OrderBookEvent struct {
	Market string
	Action string
	Side   string
	Price  string
	Amount string
}

type TradeEvent struct {
	Market    string
	TradeID   string
	Side      string
	Price     float64
	Amount    float64
	Timestamp int64
}

type PusherEvent struct {
	Event   string          `json:"event"`
	Data    json.RawMessage `json:"data"`
	Channel string          `json:"channel,omitempty"`
}

type RawPusherEvent struct {
	Event   string `json:"event"`
	Data    string `json:"data"`
	Channel string `json:"channel"`
}

type OrderBookData struct {
	Price  json.Number `json:"limitPrice"`
	Amount json.Number `json:"amount"`
}

type TradeData struct {
	ID        string      `json:"_id"`
	Price     json.Number `json:"price"`
	Amount    json.Number `json:"amount"`
	Timestamp int64       `json:"date"`
}
