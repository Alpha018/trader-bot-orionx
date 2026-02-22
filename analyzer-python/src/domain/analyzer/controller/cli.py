import time
import schedule
from src.config.logger import setup_logger

from src.config.config_service import ConfigService
from src.database.db import Database
from src.domain.analyzer.repository.market_repo import MarketDataRepository
from src.domain.analyzer.repository.account_repo import AccountRepository
from src.domain.analyzer.provider.trading_client import TradingExecutorClient
from src.domain.analyzer.service.strategy_service import StrategyService
from src.domain.analyzer.service.analyze_usecase import AnalyzeMarketUseCase

logger = setup_logger("AnalyzerCLI")

def run_scheduler():
    logger.info("Analyzer Python starting (Vertical Slicing Refactored).")
    
    logger.info("Waiting for Go backend to be ready...")
    time.sleep(5)
    
    config_service = ConfigService()
    markets_to_scan = config_service.get_markets()
    analysis_depth = config_service.get_analysis_depth()
    
    logger.info(f"Loaded target markets: {markets_to_scan} | Analysis Depth: {analysis_depth}")

    executor = TradingExecutorClient(config_service)
    executor.connect()
    
    database = Database(config_service)
    
    while True:
        try:
            db_session = next(database.get_db())
            
            market_repo = MarketDataRepository(db_session)
            account_repo = AccountRepository(db_session)
            
            use_case = AnalyzeMarketUseCase(market_repo, account_repo, executor, analysis_depth=analysis_depth)
            use_case.execute(markets_to_scan)
            
        except Exception as e:
            logger.error(f"Error in analysis loop: {e}")
        finally:
            if 'db_session' in locals():
                db_session.close()
                
        time.sleep(30)

if __name__ == "__main__":
    run_scheduler()
