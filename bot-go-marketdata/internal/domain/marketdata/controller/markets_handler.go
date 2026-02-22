package controller

import (
	"github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/domain/marketdata/service"
)

type MarketsHandler struct {
	svc *service.MarketDataService
}

func NewMarketsHandler(svc *service.MarketDataService) *MarketsHandler {
	return &MarketsHandler{svc: svc}
}

func (h *MarketsHandler) List(ctx http.Context) error {
	markets := h.svc.ListMarkets()
	return ctx.JSON(200, map[string]interface{}{
		"data": markets,
	})
}
