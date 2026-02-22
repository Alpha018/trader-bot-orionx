import grpc
from typing import Dict, Any, Optional
from src.config.config_service import ConfigService
from src.config.logger import setup_logger

try:
    import trading_pb2
    import trading_pb2_grpc
except ImportError:
    pass

logger = setup_logger("TradingClient")

class TradingExecutorClient:
    def __init__(self, config_service: ConfigService):
        self.target = config_service.get_executor_target()
        self.channel = None
        self.stub = None

    def connect(self):
        try:
            self.channel = grpc.insecure_channel(self.target)
            self.stub = trading_pb2_grpc.TradingExecutorStub(self.channel)
        except Exception as e:
            logger.error(f"Failed to connect to gRPC server at {self.target}: {e}")
            raise

    def execute_trade(self, market: str, side: str, price: float, amount: float, signal_id: str) -> bool:
        if not self.stub:
            logger.error("gRPC stub not initialized. Call connect() first.")
            return False

        try:
            signal = trading_pb2.TradeSignal(
                market=market,
                side=side,
                target_price=float(price),
                amount=float(amount),
                dry_run=True, 
                signal_id=signal_id
            )
            response = self.stub.ExecuteTrade(signal)
            
            if response.success:
                logger.info(f"gRPC ExecuteTrade Success: {response.message}")
                return True
            else:
                logger.warning(f"gRPC ExecuteTrade Failed: {response.message}")
                return False
                
        except Exception as e:
            logger.error(f"Failed to send gRPC trade signal: {e}")
            return False
