import os
from sqlalchemy import create_engine
from sqlalchemy.orm import declarative_base, sessionmaker

# Configuramos la URL desde las variables de entorno inyectadas por docker-compose
db_user = os.getenv("DB_USER", "orionx")
db_password = os.getenv("DB_PASSWORD", "orionx_pass")
db_host = os.getenv("DB_HOST", "postgres-db")
db_port = os.getenv("DB_PORT", "5432")
db_name = os.getenv("DB_NAME", "orionx_db")

DATABASE_URL = f"postgresql://{db_user}:{db_password}@{db_host}:{db_port}/{db_name}"

engine = create_engine(DATABASE_URL)
SessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=engine)
Base = declarative_base()

def get_db():
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()
