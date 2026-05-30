"""
FlexiKanban Split Model — centralised configuration.

All tunables are loaded from environment variables (or .env file)
via Pydantic BaseSettings.  Import the singleton ``settings`` object
anywhere in the project:

    from config import settings

Logging is configured via ``setup_logging()`` which is called at
module load time.  All modules should use:

    from loguru import logger
"""

import json
import sys
from pathlib import Path

from loguru import logger
from pydantic_settings import BaseSettings, SettingsConfigDict


BASE_DIR = Path(__file__).resolve().parent


class Settings(BaseSettings):
    model_config = SettingsConfigDict(
        env_file=".env",
        env_file_encoding="utf-8",
        case_sensitive=False,
    )

    # ── PostgreSQL ──────────────────────────────────────────────
    postgres_user: str = "flexikanban"
    postgres_password: str = "flexikanban"
    postgres_host: str = "localhost"
    postgres_port: int = 5432
    postgres_db: str = "flexikanban"

    @property
    def database_url(self) -> str:
        return (
            f"postgresql+asyncpg://{self.postgres_user}:{self.postgres_password}"
            f"@{self.postgres_host}:{self.postgres_port}/{self.postgres_db}"
        )

    # ── Kafka ───────────────────────────────────────────────────
    kafka_bootstrap_servers: str = "localhost:9092"
    kafka_topic_request: str = "kanban.ml.split.request"
    kafka_topic_result: str = "kanban.ml.split.result"
    kafka_consumer_group: str = "ml-worker-group"

    # ── ML / Training ───────────────────────────────────────────
    model_en_name: str = "google/flan-t5-base"
    model_ru_name: str = "cointegrated/rut5-base-multitask"

    model_en_path: str = str(BASE_DIR / "models" / "flan-t5-base")
    model_ru_path: str = str(BASE_DIR / "models" / "ruT5-base")

    dataset_en_path: str = str(BASE_DIR / "kanban_dataset_en.csv")
    dataset_ru_path: str = str(BASE_DIR / "kanban_dataset_ru.csv")

    max_input_length: int = 128
    max_target_length: int = 128
    train_batch_size: int = 16
    eval_batch_size: int = 32
    learning_rate: float = 3e-4
    num_epochs: int = 10
    weight_decay: float = 0.01
    warmup_steps: int = 200
    gradient_accumulation_steps: int = 2
    early_stopping_patience: int = 3
    seed: int = 42

    # ── Inference / Worker ──────────────────────────────────────
    use_quantization: bool = True
    generation_max_length: int = 128

    # Per-language decoding parameters (tune via ml/tune_generation.py)
    gen_en_num_beams: int = 4
    gen_en_do_sample: bool = True
    gen_en_temperature: float = 0.4
    gen_en_top_p: float = 0.9
    gen_en_top_k: int = 0
    gen_en_repetition_penalty: float = 1.05
    gen_en_length_penalty: float = 1.0
    gen_en_no_repeat_ngram_size: int = 0

    gen_ru_num_beams: int = 4
    gen_ru_do_sample: bool = True
    gen_ru_temperature: float = 0.4
    gen_ru_top_p: float = 0.9
    gen_ru_top_k: int = 0
    gen_ru_repetition_penalty: float = 1.05
    gen_ru_length_penalty: float = 1.0
    gen_ru_no_repeat_ngram_size: int = 0

    def get_generation_params(self, lang: str) -> dict:
        """Return decoding parameters for the given language."""
        prefix = f"gen_{lang}_"
        return {
            "num_beams": getattr(self, f"{prefix}num_beams"),
            "do_sample": getattr(self, f"{prefix}do_sample"),
            "temperature": getattr(self, f"{prefix}temperature"),
            "top_p": getattr(self, f"{prefix}top_p"),
            "top_k": getattr(self, f"{prefix}top_k"),
            "repetition_penalty": getattr(self, f"{prefix}repetition_penalty"),
            "length_penalty": getattr(self, f"{prefix}length_penalty"),
            "no_repeat_ngram_size": getattr(self, f"{prefix}no_repeat_ngram_size"),
        }

    # Dynamic batching: wait up to N ms or collect M tasks
    batch_wait_ms: int = 100
    batch_max_size: int = 8

    # ── API ─────────────────────────────────────────────────────
    api_host: str = "0.0.0.0"
    api_port: int = 8000
    api_cors_allowed_origins: str = ""
    api_cors_allow_origin_regex: str = ""

    def get_api_cors_allowed_origins(self) -> list[str]:
        """Return allowed CORS origins from JSON array or comma-separated env."""
        raw_value = self.api_cors_allowed_origins.strip()
        if not raw_value:
            return []

        if raw_value.startswith("["):
            try:
                parsed = json.loads(raw_value)
            except json.JSONDecodeError:
                parsed = None

            if isinstance(parsed, list):
                return [
                    str(item).strip()
                    for item in parsed
                    if str(item).strip()
                ]

        return [
            item.strip()
            for item in raw_value.split(",")
            if item.strip()
        ]

    # ── Observability ────────────────────────────────────────────
    auth_enabled: bool = True
    auth_token_validation_mode: str = "jwks"
    auth_jwt_issuer: str = "http://95.174.95.196"
    auth_jwt_audience: str = "flexikanban-services"
    auth_jwt_jwks_url: str = "http://95.174.95.196/.well-known/jwks.json"
    auth_jwt_public_key_pem: str = ""
    auth_jwt_jwks_cache_ttl_seconds: int = 600
    auth_jwt_http_timeout_seconds: float = 3.0
    auth_introspection_url: str = ""
    auth_introspection_client_id: str = ""
    auth_introspection_client_secret: str = ""
    auth_introspection_auth_method: str = "client_secret_basic"
    auth_introspection_cache_ttl_seconds: float = 15.0
    auth_introspection_http_timeout_seconds: float = 3.0

    worker_metrics_port: int = 9090


settings = Settings()


# ── Logging (loguru) ─────────────────────────────────────────────

def setup_logging() -> None:
    """Configure loguru: coloured console + rotated log file."""
    logger.remove()

    # Console (stderr, coloured)
    logger.add(
        sys.stderr,
        format=(
            "<green>{time:YYYY-MM-DD HH:mm:ss}</green> | "
            "<level>{level: <8}</level> | "
            "<cyan>{name}</cyan>:<cyan>{function}</cyan>:<cyan>{line}</cyan> — "
            "<level>{message}</level>"
        ),
        level="DEBUG",
        colorize=True,
    )

    # Rotated file
    log_path = BASE_DIR / "logs" / "app.log"
    log_path.parent.mkdir(parents=True, exist_ok=True)
    logger.add(
        str(log_path),
        rotation="10 MB",
        retention="7 days",
        compression="zip",
        format=(
            "{time:YYYY-MM-DD HH:mm:ss} | {level: <8} | "
            "{name}:{function}:{line} — {message}"
        ),
        level="DEBUG",
    )


setup_logging()
