package handlers

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/application/marketdata/usecases"
)

type MarketsHandler struct {
	uc *usecases.MarketDataUseCase
}

func NewMarketsHandler(uc *usecases.MarketDataUseCase) *MarketsHandler {
	return &MarketsHandler{uc: uc}
}

func (h *MarketsHandler) List(ctx http.Context) error {
	markets := h.uc.ListMarkets()
	return ctx.JSON(200, map[string]interface{}{
		"data": markets,
	})
}
