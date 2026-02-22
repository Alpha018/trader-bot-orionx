package controller

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	v1 "orionx-executor/api/trading/v1"
	"orionx-executor/internal/domain/trading/provider"
)

type TradingHandler struct {
	v1.UnimplementedTradingExecutorServer
	log     *log.Helper
	private *provider.OrionxPrivateClient
}

func NewTradingHandler(private *provider.OrionxPrivateClient, logger log.Logger) *TradingHandler {
	return &TradingHandler{
		log:     log.NewHelper(log.With(logger, "module", "controller/grpc")),
		private: private,
	}
}

func (h *TradingHandler) ExecuteTrade(ctx context.Context, req *v1.TradeSignal) (*v1.TradeResponse, error) {
	h.log.Infof("[gRPC] Received Trade Signal: Market=%s Side=%s Price=%.2f Amount=%.2f DryRun=%v SignalID=%s",
		req.Market, req.Side, req.TargetPrice, req.Amount, req.DryRun, req.SignalId)

	if req.DryRun {
		return &v1.TradeResponse{
			Success: true,
			Message: "Dry run signal received and logged successfully",
			TxId:    "",
		}, nil
	}

	return &v1.TradeResponse{
		Success: false,
		Message: "Real execution is currently disabled for safety",
	}, nil
}

func (h *TradingHandler) GetBalances(ctx context.Context, req *v1.GetBalancesRequest) (*v1.GetBalancesResponse, error) {
	h.log.Infof("[gRPC] Fetching account balances from OrionX")
	wallets, err := h.private.GetBalances(ctx)
	if err != nil {
		h.log.Errorf("Failed to fetch balances: %v", err)
		return nil, err
	}

	h.log.Infof("[gRPC] Fetched %d wallets from OrionX", len(wallets))
	balances := make([]*v1.Balance, 0, len(wallets))
	for _, w := range wallets {
		h.log.Infof("[gRPC] Wallet: %s, Scaled Amount: %.8f", w.Currency, w.Amount)
		balances = append(balances, &v1.Balance{
			Currency:  w.Currency,
			Available: w.Amount,
		})
	}

	return &v1.GetBalancesResponse{
		Balances: balances,
	}, nil
}
