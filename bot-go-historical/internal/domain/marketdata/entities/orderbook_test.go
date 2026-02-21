package entities

import (
	"testing"
)

func TestOrderBook_ApplyEvent(t *testing.T) {
	ob := NewOrderBook("BTCCLP")

	// Test New Bid
	ob.ApplyEvent("buy", "new", OrderBookLevel{Price: "1000", Amount: "1.5"})
	if len(ob.Bids) != 1 {
		t.Fatalf("expected 1 bid, got %d", len(ob.Bids))
	}

	// Test Update Bid
	ob.ApplyEvent("buy", "updated", OrderBookLevel{Price: "1000", Amount: "2.5"})
	if ob.Bids["1000"].Amount != "2.5" {
		t.Fatalf("expected amount 2.5, got %s", ob.Bids["1000"].Amount)
	}

	// Test Delete Bid
	ob.ApplyEvent("buy", "deleted", OrderBookLevel{Price: "1000", Amount: "0"})
	if len(ob.Bids) != 0 {
		t.Fatalf("expected 0 bids, got %d", len(ob.Bids))
	}
}

func TestOrderBook_Snapshot(t *testing.T) {
	ob := NewOrderBook("BTCCLP")
	ob.ApplyEvent("buy", "new", OrderBookLevel{Price: "1000", Amount: "1"})
	ob.ApplyEvent("buy", "new", OrderBookLevel{Price: "2000", Amount: "2"})
	ob.ApplyEvent("sell", "new", OrderBookLevel{Price: "3000", Amount: "3"})
	ob.ApplyEvent("sell", "new", OrderBookLevel{Price: "2500", Amount: "2.5"})

	bids, asks := ob.Snapshot(1)
	if len(bids) != 1 {
		t.Fatalf("expected 1 bid due to depth, got %d", len(bids))
	}
	if bids[0].Price != "2000" { // descending
		t.Fatalf("expected highest bid 2000, got %s", bids[0].Price)
	}

	if asks[0].Price != "2500" { // ascending
		t.Fatalf("expected lowest ask 2500, got %s", asks[0].Price)
	}
}
