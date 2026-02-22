from sqlalchemy.orm import Session
from typing import List, Optional

from src.domain.analyzer.dto.domain_dto import TradeEvent, Candle, OrderbookSnapshot
from src.domain.analyzer.model.domain_model import TradeEventModel, CandleModel, OrderbookSnapshotModel

class MarketDataRepository:
    def __init__(self, db: Session):
        self.db = db

    def get_latest_trades(self, market: str, limit: int = 100) -> List[TradeEvent]:
        db_trades = self.db.query(TradeEventModel).filter(
            TradeEventModel.market == market
        ).order_by(TradeEventModel.timestamp.desc()).limit(limit).all()
        
        db_trades.reverse()
        
        return [
            TradeEvent(
                id=t.id, market=t.market, side=t.side, 
                price=t.price, amount=t.amount, timestamp=t.timestamp
            ) for t in db_trades
        ]
        
    def get_latest_price(self, market: str) -> Optional[float]:
        trade = self.db.query(TradeEventModel).filter(
            TradeEventModel.market == market
        ).order_by(TradeEventModel.timestamp.desc()).first()
        return trade.price if trade else None

    def get_latest_candles(self, market: str, limit: int = 100) -> List[Candle]:
        db_candles = self.db.query(CandleModel).filter(
            CandleModel.market == market
        ).order_by(CandleModel.timestamp.desc()).limit(limit).all()
        
        db_candles.reverse()
        
        return [
            Candle(
                id=c.id, market=c.market, timestamp=c.timestamp,
                open=c.open, high=c.high, low=c.low, close=c.close, volume=c.volume
            ) for c in db_candles
        ]

    def get_latest_orderbook_snapshot(self, market: str) -> Optional[OrderbookSnapshot]:
        db_snapshot = self.db.query(OrderbookSnapshotModel).filter(
            OrderbookSnapshotModel.market == market
        ).order_by(OrderbookSnapshotModel.timestamp.desc()).first()
        
        if not db_snapshot:
            return None
            
        return OrderbookSnapshot(
            id=db_snapshot.id, market=db_snapshot.market,
            bids=db_snapshot.bids, asks=db_snapshot.asks, timestamp=db_snapshot.timestamp
        )
