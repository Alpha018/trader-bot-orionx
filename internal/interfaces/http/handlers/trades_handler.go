package handlers

import (
	"strconv"

	"github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/application/marketdata/usecases"
)

type TradesHandler struct {
	uc *usecases.MarketDataUseCase
}

func NewTradesHandler(uc *usecases.MarketDataUseCase) *TradesHandler {
	return &TradesHandler{uc: uc}
}

func (h *TradesHandler) Get(ctx http.Context) error {
	market := ctx.Vars().Get("market")
	limitStr := ctx.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	trades, err := h.uc.GetTrades(market, limit)
	if err != nil {
		return ctx.JSON(404, map[string]string{"error": err.Error()})
	}

	return ctx.JSON(200, map[string]interface{}{
		"market": market,
		"trades": trades,
	})
}
