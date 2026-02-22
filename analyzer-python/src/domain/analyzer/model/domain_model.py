from sqlalchemy import Column, String, Float, BigInteger, DateTime
from sqlalchemy.dialects.postgresql import JSONB
from src.database.db import Base

class TradeEventModel(Base):
    __tablename__ = "trade_events"

    id = Column("_id", String, primary_key=True, index=True)
    market = Column(String, index=True)
    side = Column("type", String, index=True) 
    price = Column(Float)
    amount = Column(Float)
    timestamp = Column(BigInteger, index=True)

class UserAssetModel(Base):
    __tablename__ = "user_assets"
    currency = Column(String, primary_key=True)
    amount = Column(Float)
    updated_at = Column(DateTime)

class UserOrderModel(Base):
    __tablename__ = "user_orders"
    id = Column("_id", String, primary_key=True)
    market = Column(String, index=True)
    type = Column(String)
    amount = Column(Float)
    limit_price = Column(Float)
    status = Column(String, index=True)
    created_at = Column(DateTime)

class UserAssetHistoryModel(Base):
    __tablename__ = "user_asset_history"
    id = Column(BigInteger, primary_key=True, autoincrement=True)
    timestamp = Column(DateTime, index=True)
    currency = Column(String, index=True)
    amount = Column(Float)

class CandleModel(Base):
    __tablename__ = "candles"
    id = Column("_id", String, primary_key=True)
    market = Column(String, index=True)
    timestamp = Column(BigInteger, index=True)
    open = Column(Float)
    high = Column(Float)
    low = Column(Float)
    close = Column(Float)
    volume = Column(Float)

class OrderbookSnapshotModel(Base):
    __tablename__ = "orderbook_snapshots"
    id = Column(BigInteger, primary_key=True, autoincrement=True)
    market = Column(String, index=True)
    bids = Column(JSONB)
    asks = Column(JSONB)
    timestamp = Column(DateTime, index=True)
