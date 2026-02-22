from sqlalchemy.orm import Session
from typing import List, Optional
from datetime import datetime, timedelta

from src.domain.analyzer.dto.domain_dto import UserAsset
from src.domain.analyzer.model.domain_model import UserAssetModel, UserOrderModel, UserAssetHistoryModel

class AccountRepository:
    def __init__(self, db: Session):
        self.db = db

    def get_all_balances(self) -> List[UserAsset]:
        db_assets = self.db.query(UserAssetModel).filter(UserAssetModel.amount > 0).all()
        return [UserAsset(currency=a.currency, amount=a.amount) for a in db_assets]

    def has_open_orders(self, market: str) -> bool:
        count = self.db.query(UserOrderModel).filter(
            UserOrderModel.market == market, 
            UserOrderModel.status == "open"
        ).count()
        return count > 0

    def get_historical_portfolio_value(
        self, 
        hours_ago: int = 24, 
        minutes_ago: int = 0,
        current_prices: dict = None
    ) -> Optional[float]:
        target_time = datetime.utcnow() - timedelta(hours=hours_ago, minutes=minutes_ago)
        history = self.db.query(UserAssetHistoryModel).filter(
            UserAssetHistoryModel.timestamp <= target_time
        ).order_by(UserAssetHistoryModel.timestamp.desc()).all()
        
        if not history:
            return None
            
        latest_history = {}
        for h in history:
            if h.currency not in latest_history:
                latest_history[h.currency] = h.amount
                
        if not current_prices:
            current_prices = {"CLP": 1.0, "USDT": 980.0}
            
        total_val = 0.0
        for curr, amt in latest_history.items():
            price = current_prices.get(curr, 0.0)
            if curr == "CLP":
                total_val += amt
            else:
                total_val += amt * price
            
        return total_val
