import time
from typing import Optional, Dict, Any, List
from src.config.logger import setup_logger

from src.domain.analyzer.repository.market_repo import MarketDataRepository
from src.domain.analyzer.repository.account_repo import AccountRepository
from src.domain.analyzer.provider.trading_client import TradingExecutorClient
from src.domain.analyzer.service.strategy_service import StrategyService

logger = setup_logger("AnalyzeUseCase")

class AnalyzeMarketUseCase:
    INVESTMENT_PCT = 0.5

    def __init__(
        self, 
        market_repo: MarketDataRepository, 
        account_repo: AccountRepository,
        executor_client: TradingExecutorClient,
        analysis_depth: int = 100
    ):
        self.market_repo = market_repo
        self.account_repo = account_repo
        self.executor_client = executor_client
        self.analysis_depth = analysis_depth
        self.active_signals = {}
        
    def execute(self, markets: list[str] = None):
        if markets is None:
            markets = ["BTCCLP", "ETHCLP", "USDTCLP"]
            
        logger.debug(f"Starting analysis cycle for markets: {markets}")
        
        balances = self.account_repo.get_all_balances()
        balance_strings = [f"{b.amount:.8g} {b.currency}" for b in balances]
        logger.info(f"Global Balances: {' | '.join(balance_strings)}")
        
        current_prices_clp = {"CLP": 1.0}
        
        for m in markets:
            if m.endswith("CLP"):
                base = m[:-3]
                price = self.market_repo.get_latest_price(m) or 0.0
                current_prices_clp[base] = price
                
        for m in markets:
            if m.endswith("USDT"):
                base = m[:-4]
                if base not in current_prices_clp:
                    price_in_usdt = self.market_repo.get_latest_price(m) or 0.0
                    usdt_clp_price = current_prices_clp.get("USDT", 980.0)
                    current_prices_clp[base] = price_in_usdt * usdt_clp_price
            
        logger.info(f"Current Cross-Rates Dictionary (CLP ref): {current_prices_clp}")
            
        total_value_clp = self.account_repo.get_historical_portfolio_value(
            hours_ago=0, minutes_ago=0, current_prices=current_prices_clp
        ) or 0.0
        
        logger.info(f"ESTIMATED TOTAL VALUE: {total_value_clp:,.0f} CLP")
        
        hist_value = self.account_repo.get_historical_portfolio_value(
            hours_ago=0, minutes_ago=5, current_prices=current_prices_clp
        )
        if hist_value and hist_value > 0:
            growth = total_value_clp - hist_value
            growth_pct = (growth / hist_value) * 100
            logger.info(f"PORTFOLIO GROWTH (5m): {growth:+,.0f} CLP ({growth_pct:+.2f}%)")
        else:
            logger.info("PORTFOLIO GROWTH: Not enough historical data yet.")

        for market in markets:
            self._analyze_single_market(market, balances)
            
    def _analyze_single_market(self, market: str, balances: list):
        if market.endswith("CLP"):
            quote_currency = "CLP"
            base_currency = market[:-3]
        elif market.endswith("USDT"):
            quote_currency = "USDT"
            base_currency = market[:-4]
        elif market.endswith("BTC"):
            quote_currency = "BTC"
            base_currency = market[:-3]
        else:
            logger.warning(f"Unsupported quote currency format for market {market}")
            return
            
        base_balance = next((b.amount for b in balances if b.currency == base_currency), 0.0)
        quote_balance = next((b.amount for b in balances if b.currency == quote_currency), 0.0)
        latest_price = self.market_repo.get_latest_price(market) or 0.0
        
        if self.account_repo.has_open_orders(market):
            logger.info(f"[{market}] Open orders already exist. Waiting.")
            return
            
        from datetime import datetime
        
        recent_candles = self.market_repo.get_latest_candles(market, limit=self.analysis_depth)
        data_source = "CANDLES"
        
        if not recent_candles:
            recent_trades = self.market_repo.get_latest_trades(market, limit=self.analysis_depth)
            if not recent_trades:
                return
            data_source = "TRADES"
            prices = [t.price for t in recent_trades]
            start_ts = recent_trades[0].timestamp
            end_ts = recent_trades[-1].timestamp
        else:
            prices = [c.close for c in recent_candles]
            start_ts = recent_candles[0].timestamp
            end_ts = recent_candles[-1].timestamp
            
        start_date = datetime.fromtimestamp(start_ts / 1000.0).strftime('%Y-%m-%d %H:%M:%S')
        end_date = datetime.fromtimestamp(end_ts / 1000.0).strftime('%Y-%m-%d %H:%M:%S')
        
        if data_source == "CANDLES" and latest_price:
            prices.append(latest_price)
            logger.info(f"[{market}] Analysis Data: {len(prices)-1} {data_source} + 1 REALTIME TICK | From: {start_date} | To: {end_date} (Latest: {latest_price:,.8g})")
        else:
            logger.info(f"[{market}] Analysis Data: {len(prices)} {data_source} | From: {start_date} | To: {end_date}")
        
        signal = StrategyService.evaluate_sma_crossover(prices)
        
        if signal:
            logger.info(f"[{market}] STRATEGY SIGNAL detected: {signal} at Price {latest_price:,.8g} {quote_currency}")
            self._handle_signal(market, signal, base_currency, quote_currency, base_balance, quote_balance, latest_price)
            
    def _handle_signal(
        self, market: str, signal: str, base_currency: str, quote_currency: str, 
        base_balance: float, quote_balance: float, latest_price: float
    ):
        if not latest_price or latest_price <= 0:
            logger.error(f"[{market}] Invalid latest price, cannot execute signal.")
            return

        if self.active_signals.get(market) == signal:
            logger.info(f"[{market}] Signal {signal} already active. Skipping execution.")
            return

        signal_id = f"sig_{market}_{signal}_{int(time.time() // 60)}"
        
        amount = 0.0
        min_quote_required = 1000 if quote_currency == "CLP" else (1.0 if quote_currency == "USDT" else 0.0001)

        if signal == "buy":
            if quote_balance >= min_quote_required:
                invest_amount = quote_balance * self.INVESTMENT_PCT
                amount = invest_amount / latest_price
            else:
                logger.warning(f"[{market}] Insufficient {quote_currency} ({quote_balance}) for BUY signal.")
                return
                
        elif signal == "sell":
            notional_quote_value = base_balance * latest_price
            if notional_quote_value >= min_quote_required:
                amount = base_balance * self.INVESTMENT_PCT
            else:
                logger.warning(f"[{market}] Insufficient {base_currency} (Valued at ~{notional_quote_value} {quote_currency}) for SELL signal.")
                return

        if amount > 0:
            snapshot = self.market_repo.get_latest_orderbook_snapshot(market)
            has_liquidity = StrategyService.check_liquidity(snapshot, signal, amount, latest_price)
            
            if not has_liquidity:
                logger.warning(f"[{market}] Skipping trade due to low liquidity / high slippage for targeted amount {amount}.")
                return

            success = self.executor_client.execute_trade(
                market=market,
                side=signal,
                price=latest_price,
                amount=amount,
                signal_id=signal_id
            )
            
            if success:
                self.active_signals[market] = signal
