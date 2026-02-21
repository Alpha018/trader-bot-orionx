package entities

import (
	"testing"
)

func TestTradeBuffer(t *testing.T) {
	tb := NewTradeBuffer("BTCCLP", 3)

	tb.AddTrade(Trade{ID: "1", Price: 100.0})
	tb.AddTrade(Trade{ID: "2", Price: 200.0})
	tb.AddTrade(Trade{ID: "3", Price: 300.0})
	tb.AddTrade(Trade{ID: "4", Price: 400.0}) // Should overwrite "1"

	latest := tb.GetLatest(2)
	if len(latest) != 2 {
		t.Fatalf("expected 2 trades, got %d", len(latest))
	}

	if latest[0].ID != "4" {
		t.Fatalf("expected trade 4 to be latest, got %s", latest[0].ID)
	}
	if latest[1].ID != "3" {
		t.Fatalf("expected trade 3 to be second latest, got %s", latest[1].ID)
	}
}
