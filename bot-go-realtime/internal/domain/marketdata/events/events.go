package events

// Domain events are passed from infrastructure (WS) to application
type OrderBookEvent struct {
	Market string
	Action string // "new", "updated", "deleted"
	Side   string // "buy", "sell"
	Price  string
	Amount string
}

type TradeEvent struct {
	Market    string
	TradeID   string
	Side      string // "buy" or "sell"
	Price     float64
	Amount    float64
	Timestamp int64
}
