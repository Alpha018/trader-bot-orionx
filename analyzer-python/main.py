import time
import logging
import os
import pandas as pd
import grpc
from sqlalchemy.orm import Session
from database import engine, SessionLocal
from models import TradeEvent, UserAsset, UserOrder
import trading_pb2
import trading_pb2_grpc

logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(name)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

# Configuración de gRPC
GRPC_TARGET = os.getenv("GRPC_TARGET", "bot-go-realtime:9000")

def get_latest_data(db: Session, market: str = "BTCCLP", limit: int = 100):
    """Obtiene los últimos trades de la base de datos y los retorna como DataFrame"""
    query = db.query(TradeEvent).filter(TradeEvent.market == market).order_by(TradeEvent.timestamp.desc()).limit(limit)
    df = pd.read_sql(query.statement, engine)
    # Revertimos para que el tiempo sea ascendente
    return df.iloc[::-1].reset_index(drop=True)

def get_asset_balance(db: Session, currency: str):
    """Obtiene el balance de una moneda desde la base de datos (sincronizada por Go)"""
    asset = db.query(UserAsset).filter(UserAsset.currency == currency).first()
    return asset.amount if asset else 0.0

def has_open_orders(db: Session, market: str):
    """Verifica si hay órdenes abiertas para un mercado específico"""
    count = db.query(UserOrder).filter(UserOrder.market == market, UserOrder.status == "open").count()
    return count > 0

# State to avoid duplicate signals in the same session
active_signals = {} 

def get_clp_balance(stub):
    """Obtiene el balance de CLP desde el bot de Go"""
    try:
        response = stub.GetBalances(trading_pb2.GetBalancesRequest())
        for b in response.balances:
            if b.currency == "CLP":
                return b.available
    except Exception as e:
        logger.error(f"Failed to fetch balances: {e}")
    return 0.0

def send_trade_signal(stub, market, side, price, amount):
    """Envía una señal de trading vía gRPC"""
    try:
        # Generamos un Signal ID basado en el tiempo y el tipo (para evitar duplicados en el mismo ciclo)
        signal_id = f"sig_{market}_{side}_{int(time.time() // 60)}" 
        
        if active_signals.get(market) == side:
            logger.info(f"Signal for {market} {side} already active. Skipping.")
            return

        signal = trading_pb2.TradeSignal(
            market=market,
            side=side,
            target_price=float(price),
            amount=float(amount),
            dry_run=True, # Siempre True por ahora como pidió el usuario
            signal_id=signal_id
        )
        response = stub.ExecuteTrade(signal)
        if response.success:
            active_signals[market] = side
            logger.info(f"gRPC Response: {response.message} (Success: {response.success})")
        else:
            logger.warning(f"gRPC Response Error: {response.message}")
            
    except Exception as e:
        logger.error(f"Failed to send gRPC signal: {e}")

def simple_strategy(df):
    """Estrategia de cruce de medias móviles simple (SMA Crossover)"""
    if len(df) < 50: 
        logger.info(f"Insufficient data for strategy: {len(df)}/50 rows.")
        return None
    
    df['sma_short'] = df['price'].rolling(window=10).mean()
    df['sma_long'] = df['price'].rolling(window=30).mean()
    
    last_row = df.iloc[-1]
    prev_row = df.iloc[-2]
    
    short_now = last_row['sma_short']
    long_now = last_row['sma_long']
    short_prev = prev_row['sma_short']
    long_prev = prev_row['sma_long']

    logger.debug(f"SMA Stats - Short: {short_now:,.2f} (prev: {short_prev:,.2f}) | Long: {long_now:,.2f} (prev: {long_prev:,.2f})")

    # Cruce alcista (Compra)
    if short_prev <= long_prev and short_now > long_now:
        logger.info(f"BULLISH CROSSOVER: SMA Short ({short_now:,.2f}) crossed above Long ({long_now:,.2f})")
        return "buy"
    
    # Cruce bajista (Venta)
    elif short_prev >= long_prev and short_now < long_now:
        logger.info(f"BEARISH CROSSOVER: SMA Short ({short_now:,.2f}) crossed below Long ({long_now:,.2f})")
        return "sell"
    
    # No crossover
    if short_now > long_now:
        logger.info(f"Trend: BULLISH (Short > Long) but no crossover occurred.")
    else:
        logger.info(f"Trend: BEARISH (Short < Long) but no crossover occurred.")
        
    return None

def main():
    logger.info(f"Analyzer Python starting. Connecting to gRPC at {GRPC_TARGET}")
    
    # Parámetros de Riesgo
    INVESTMENT_PCT = 0.50 # Alocar 50% del balance disponible
    
    # Esperar un poco a que los otros servicios suban
    time.sleep(5)
    
    channel = grpc.insecure_channel(GRPC_TARGET)
    stub = trading_pb2_grpc.TradingExecutorStub(channel)
    
    while True:
        try:
            db = SessionLocal()
            # 1. Obtener balances desde la DB (Sincronizada por Go)
            clp_balance = get_asset_balance(db, "CLP")
            btc_balance = get_asset_balance(db, "BTC")
            logger.info(f"Balances: {clp_balance:,.0f} CLP | {btc_balance:.8f} BTC")

            # 2. Verificar si ya hay órdenes operando para evitar sobre-alocación
            if has_open_orders(db, "BTCCLP"):
                logger.info("Open orders already exist for BTCCLP. Waiting.")
                db.close()
                time.sleep(30)
                continue

            # 3. Analizamos BTCCLP
            df = get_latest_data(db, market="BTCCLP")
            
            if not df.empty:
                latest_price = df['price'].iloc[-1]
                logger.debug(f"Latest Price: {latest_price:,.0f}")
                
                signal = simple_strategy(df)
                if signal:
                    logger.info(f"STRATEGY SIGNAL detected: {signal}")
                    
                    if signal == "buy":
                        if clp_balance > 1000: # Mínimo para operar
                            # Invertimos el % definido del balance CLP
                            invest_amount_clp = clp_balance * INVESTMENT_PCT
                            amount_to_buy = invest_amount_clp / latest_price
                            
                            send_trade_signal(
                                stub=stub,
                                market="BTCCLP",
                                side="buy",
                                price=latest_price,
                                amount=amount_to_buy
                            )
                        else:
                            logger.warning(f"Insufficient CLP ({clp_balance}) for BUY signal.")
                    
                    elif signal == "sell":
                        if btc_balance > 0.0001: # MínimoBTC para vender (ejemplo)
                            # Vendemos una fracción o todo según estrategia. 
                            # Alocamos 50% de la posición actual de BTC como ejemplo.
                            amount_to_sell = btc_balance * INVESTMENT_PCT 
                            
                            send_trade_signal(
                                stub=stub,
                                market="BTCCLP",
                                side="sell",
                                price=latest_price,
                                amount=amount_to_sell
                            )
                        else:
                            logger.warning(f"Insufficient BTC ({btc_balance}) for SELL signal.")
            else:
                logger.warning("No data found in trade_events table yet.")
            
            db.close()
                
        except Exception as e:
            logger.error(f"Error in analysis loop: {e}")
            if 'db' in locals(): db.close()
            
        time.sleep(30)

if __name__ == "__main__":
    main()
