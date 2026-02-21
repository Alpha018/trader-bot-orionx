package grpc

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"

	"math"
	v1 "orionx-marketdata/api/trading/v1"
	"orionx-marketdata/internal/infrastructure/orionx/graphql/private"
)

type TradingService struct {
	v1.UnimplementedTradingExecutorServer
	log     *log.Helper
	private *private.Client
}

func NewTradingService(private *private.Client, logger log.Logger) *TradingService {
	return &TradingService{
		log:     log.NewHelper(log.With(logger, "module", "interfaces/grpc")),
		private: private,
	}
}

func (s *TradingService) ExecuteTrade(ctx context.Context, req *v1.TradeSignal) (*v1.TradeResponse, error) {
	s.log.Infof("[gRPC] Received Trade Signal: Market=%s Side=%s Price=%.2f Amount=%.2f DryRun=%v SignalID=%s",
		req.Market, req.Side, req.TargetPrice, req.Amount, req.DryRun, req.SignalId)

	// Per USER_REQUEST: for now only log, do not execute directly.
	if req.DryRun {
		return &v1.TradeResponse{
			Success: true,
			Message: "Dry run signal received and logged successfully",
			TxId:    "",
		}, nil
	}

	// Future implementation for real execution goes here
	return &v1.TradeResponse{
		Success: false,
		Message: "Real execution is currently disabled for safety",
	}, nil
}

func (s *TradingService) GetBalances(ctx context.Context, req *v1.GetBalancesRequest) (*v1.GetBalancesResponse, error) {
	s.log.Infof("[gRPC] Fetching account balances from OrionX")
	wallets, err := s.private.GetBalances(ctx)
	if err != nil {
		s.log.Errorf("Failed to fetch balances: %v", err)
		return nil, err
	}

	s.log.Infof("[gRPC] Fetched %d wallets from OrionX", len(wallets))
	balances := make([]*v1.Balance, 0, len(wallets))
	for _, w := range wallets {
		scaledAmount := float64(w.Available) / math.Pow(10, float64(w.Currency.Units))
		s.log.Debugf("[gRPC] Wallet: %s, Raw: %d, Units: %d, Scaled: %.8f", w.Currency.Code, w.Available, w.Currency.Units, scaledAmount)
		balances = append(balances, &v1.Balance{
			Currency:  w.Currency.Code,
			Available: scaledAmount,
		})
	}

	return &v1.GetBalancesResponse{
		Balances: balances,
	}, nil
}
