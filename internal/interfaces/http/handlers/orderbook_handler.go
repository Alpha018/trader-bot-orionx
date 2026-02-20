package handlers

import (
	"strconv"

	"github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/application/marketdata/usecases"
)

type OrderBookHandler struct {
	uc *usecases.MarketDataUseCase
}

func NewOrderBookHandler(uc *usecases.MarketDataUseCase) *OrderBookHandler {
	return &OrderBookHandler{uc: uc}
}

func (h *OrderBookHandler) Get(ctx http.Context) error {
	market := ctx.Vars().Get("market")
	depthStr := ctx.Query().Get("depth")
	depth := 50
	if depthStr != "" {
		if d, err := strconv.Atoi(depthStr); err == nil && d > 0 {
			depth = d
		}
	}

	ob, err := h.uc.GetOrderBook(market, depth)
	if err != nil {
		return ctx.JSON(404, map[string]string{"error": err.Error()})
	}

	bids, asks := ob.Snapshot(depth)

	return ctx.JSON(200, map[string]interface{}{
		"market": ob.Market,
		"bids":   bids,
		"asks":   asks,
	})
}
