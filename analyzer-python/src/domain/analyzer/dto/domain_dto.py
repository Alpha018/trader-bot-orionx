from dataclasses import dataclass
from datetime import datetime
from typing import List, Dict, Any, Optional

@dataclass
class TradeEvent:
    id: str
    market: str
    side: str
    price: float
    amount: float
    timestamp: int

@dataclass
class UserAsset:
    currency: str
    amount: float
    updated_at: Optional[datetime] = None

@dataclass
class UserOrder:
    id: str
    market: str
    type: str
    amount: float
    limit_price: float
    status: str
    created_at: datetime

@dataclass
class UserAssetHistory:
    timestamp: datetime
    currency: str
    amount: float

@dataclass
class Candle:
    id: str
    market: str
    timestamp: int
    open: float
    high: float
    low: float
    close: float
    volume: float

@dataclass
class OrderbookSnapshot:
    id: int
    market: str
    bids: List[Dict[str, Any]]
    asks: List[Dict[str, Any]]
    timestamp: datetime
