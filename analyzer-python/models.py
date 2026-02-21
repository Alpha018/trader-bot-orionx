from sqlalchemy import Column, String, Float, BigInteger, DateTime
from database import Base

class TradeEvent(Base):
    __tablename__ = "trade_events"

    # En SQLAlchemy, String se usará aunque la BD defina varying. 
    # Mapea directamente a las columnas levantadas por Kratos
    id = Column("_id", String, primary_key=True, index=True)
    market = Column(String, index=True)
    side = Column("type", String, index=True) 
    price = Column(Float)   # Gorm DOUBLE PRECISION map
    amount = Column(Float)
    timestamp = Column(BigInteger, index=True)

class UserAsset(Base):
    __tablename__ = "user_assets"
    currency = Column(String, primary_key=True)
    amount = Column(Float)
    updated_at = Column(DateTime)

class UserOrder(Base):
    __tablename__ = "user_orders"
    id = Column("_id", String, primary_key=True)
    market = Column(String, index=True)
    type = Column(String)
    amount = Column(Float)
    limit_price = Column(Float)
    status = Column(String, index=True)
    created_at = Column(DateTime)
