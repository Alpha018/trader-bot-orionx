package controller

import (
	"strconv"

	"github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/domain/marketdata/service"
)

type OrderBookHandler struct {
	svc *service.MarketDataService
}

func NewOrderBookHandler(svc *service.MarketDataService) *OrderBookHandler {
	return &OrderBookHandler{svc: svc}
}

func (h *OrderBookHandler) Get(ctx http.Context) error {
	market := ctx.Vars().Get("market")
	depthStr := ctx.Query().Get("depth")
	depth := 20
	if depthStr != "" {
		if d, err := strconv.Atoi(depthStr); err == nil && d > 0 {
			depth = d
		}
	}

	ob, err := h.svc.GetOrderBook(market, depth)
	if err != nil {
		return ctx.JSON(404, map[string]string{"error": err.Error()})
	}

	bids, asks := ob.Snapshot(depth)

	return ctx.JSON(200, map[string]interface{}{
		"market": market,
		"bids":   bids,
		"asks":   asks,
	})
}
