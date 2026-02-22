from typing import List, Dict, Any, Optional
import pandas as pd
from src.config.logger import setup_logger

logger = setup_logger("StrategySvc")

class StrategyService:
    @staticmethod
    def evaluate_sma_crossover(prices: List[float], short_window: int = 10, long_window: int = 30) -> Optional[str]:
        if len(prices) < max(short_window, long_window) + 2: 
            logger.info(f"Insufficient data for strategy: {len(prices)} rows.")
            return None
        
        df = pd.DataFrame({"price": prices})
        df['sma_short'] = df['price'].rolling(window=short_window).mean()
        df['sma_long'] = df['price'].rolling(window=long_window).mean()
        
        last_row = df.iloc[-1]
        prev_row = df.iloc[-2]
        
        short_now = last_row['sma_short']
        long_now = last_row['sma_long']
        short_prev = prev_row['sma_short']
        long_prev = prev_row['sma_long']

        logger.debug(f"SMA Stats - Short: {short_now:,.2f} (prev: {short_prev:,.2f}) | Long: {long_now:,.2f} (prev: {long_prev:,.2f})")

        if short_prev <= long_prev and short_now > long_now:
            logger.info(f"BULLISH CROSSOVER: SMA Short ({short_now:,.2f}) crossed above Long ({long_now:,.2f})")
            return "buy"
        elif short_prev >= long_prev and short_now < long_now:
            logger.info(f"BEARISH CROSSOVER: SMA Short ({short_now:,.2f}) crossed below Long ({long_now:,.2f})")
            return "sell"
        else:
            trend = "BULLISH" if short_now > long_now else "BEARISH"
            symbol = ">" if short_now > long_now else "<"
            logger.info(f"Trend: {trend} (Short {symbol} Long) but no crossover occurred.")
            return None

    @staticmethod
    def check_liquidity(snapshot, order_side: str, required_amount: float, required_price: float) -> bool:
        if not snapshot:
            logger.warning("No orderbook snapshot available.")
            return False

        levels = snapshot.asks if order_side == "buy" else snapshot.bids
        if not levels:
            logger.warning(f"Orderbook {order_side} side is empty.")
            return False

        try:
            parsed_levels = [{"price": float(l.get("Price", l.get("price", 0))), "amount": float(l.get("Amount", l.get("amount", 0)))} for l in levels]
        except (KeyError, ValueError, TypeError) as e:
            logger.error(f"Error parsing orderbook levels: {e}")
            return False

        if order_side == "buy":
            parsed_levels.sort(key=lambda x: x["price"])
        else:
            parsed_levels.sort(key=lambda x: x["price"], reverse=True)

        accumulated_amount = 0.0
        slippage_tolerance = 0.05

        for level in parsed_levels:
            accumulated_amount += level["amount"]
            
            if required_price > 0:
                current_slippage = abs(level["price"] - required_price) / required_price
                if current_slippage > slippage_tolerance:
                    logger.warning(f"Liquidity rejected: Exceeds 5% slippage at price {level['price']} vs target {required_price}.")
                    return False
                
            if accumulated_amount >= required_amount:
                logger.info(f"Liquidity validated for {order_side} {required_amount} against top levels.")
                return True

        logger.warning(f"Insufficient total liquidity in orderbook (accumulated: {accumulated_amount} vs required: {required_amount}).")
        return False
