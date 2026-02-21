package public

import (
	"testing"
)

func TestParseOrderBookMessage(t *testing.T) {
	data := `{"node": {"sell": true, "limitPrice": "1000", "amount": "1.5"}}`
	event, err := ParseOrderBookMessage("BTCCLP", "new", data)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if event.Side != "sell" {
		t.Fatalf("expected sell, got %s", event.Side)
	}
	if event.Price != "1000" {
		t.Fatalf("expected price 1000, got %s", event.Price)
	}
	if event.Amount != "1.5" {
		t.Fatalf("expected amount 1.5, got %s", event.Amount)
	}
}

func TestParseTradeMessage(t *testing.T) {
	data := `{"node": {"_id": "trade123", "price": "1000", "amount": "1.5", "date": 1610000000000}}`
	event, err := ParseTradeMessage("BTCCLP", data)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if event.TradeID != "trade123" {
		t.Fatalf("expected trade123, got %s", event.TradeID)
	}
	if event.Timestamp != 1610000000000 {
		t.Fatalf("expected timestamp, got %d", event.Timestamp)
	}
}
