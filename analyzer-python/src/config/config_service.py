import os
import yaml
from src.config.logger import setup_logger

logger = setup_logger("ConfigSvc")

class ConfigService:
    def __init__(self, config_path: str = "/app/configs/config.yaml"):
        self.config_path = config_path
        self.markets = ["BTCCLP", "ETHCLP", "USDTCLP"]
        self.analysis_depth = 100
        self.load_config()

    def load_config(self):
        try:
            with open(self.config_path, "r") as f:
                config = yaml.safe_load(f)
                orionx_conf = config.get("orionx", {})
                self.markets = orionx_conf.get("markets", self.markets)
                self.analysis_depth = orionx_conf.get("analysis_depth", self.analysis_depth)
        except Exception as e:
            logger.warning(f"Failed to load config from {self.config_path}: {e}")

    def get_markets(self) -> list:
        return self.markets

    def get_analysis_depth(self) -> int:
        return self.analysis_depth

    def get_database_url(self) -> str:
        db_user = os.getenv("DB_USER", "orionx")
        db_password = os.getenv("DB_PASSWORD", "orionx_pass")
        db_host = os.getenv("DB_HOST", "orion-bot-postgres-db-1")
        db_port = os.getenv("DB_PORT", "5432")
        db_name = os.getenv("DB_NAME", "orionx_db")
        return os.getenv("DATABASE_URL", f"postgresql://{db_user}:{db_password}@{db_host}:{db_port}/{db_name}")

    def get_executor_target(self) -> str:
        return os.getenv("EXECUTOR_TARGET", "bot-go-executor:9000")
