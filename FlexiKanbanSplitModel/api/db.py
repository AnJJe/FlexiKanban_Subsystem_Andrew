"""
FlexiKanban — Database layer.

Async SQLAlchemy 2.0 models & session factory for PostgreSQL.

Tables
------
* **tasks**           – incoming user tasks (the original compound text).
* **dataset_entries** – raw training pairs (input_text / target_text).
* **text_parts**      – atomic sub-tasks produced by the ML split.
* **merge_results**   – final aggregated result per task.
"""

from __future__ import annotations

import enum
import uuid
from datetime import datetime, timezone

from sqlalchemy import (
    Column,
    DateTime,
    Enum,
    ForeignKey,
    Integer,
    String,
    Text,
    func,
    text,
)
from sqlalchemy.dialects.postgresql import UUID
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine
from sqlalchemy.orm import DeclarativeBase, relationship

from config import settings

# ── Engine & session ────────────────────────────────────────────

engine = create_async_engine(
    settings.database_url,
    echo=False,
    pool_size=10,
    max_overflow=20,
)

async_session = async_sessionmaker(
    engine,
    class_=AsyncSession,
    expire_on_commit=False,
)


# ── Base ────────────────────────────────────────────────────────

class Base(DeclarativeBase):
    pass


# ── Enums ───────────────────────────────────────────────────────

class TaskStatus(str, enum.Enum):
    PENDING = "PENDING"
    PROCESSING = "PROCESSING"
    DONE = "DONE"
    ERROR = "ERROR"


# ── Models ──────────────────────────────────────────────────────

class Task(Base):
    """An incoming compound task submitted by the user."""

    __tablename__ = "tasks"

    id = Column(
        UUID(as_uuid=True),
        primary_key=True,
        default=uuid.uuid4,
    )
    user_id = Column(UUID(as_uuid=True), nullable=True, index=True)
    original_text = Column(Text, nullable=False)
    language = Column(String(5), nullable=True)
    status = Column(
        Enum(TaskStatus, name="task_status"),
        nullable=False,
        default=TaskStatus.PENDING,
        server_default=TaskStatus.PENDING.value,
    )
    created_at = Column(
        DateTime(timezone=True),
        nullable=False,
        server_default=func.now(),
        default=lambda: datetime.now(timezone.utc),
    )
    updated_at = Column(
        DateTime(timezone=True),
        nullable=False,
        server_default=func.now(),
        default=lambda: datetime.now(timezone.utc),
        onupdate=lambda: datetime.now(timezone.utc),
    )

    # relationships
    parts = relationship("TextPart", back_populates="task", cascade="all, delete-orphan")
    merge_result = relationship(
        "MergeResult",
        back_populates="task",
        uselist=False,
        cascade="all, delete-orphan",
    )


class DatasetEntry(Base):
    """A training pair (input → target) stored for reference."""

    __tablename__ = "dataset_entries"

    id = Column(Integer, primary_key=True, autoincrement=True)
    input_text = Column(Text, nullable=False)
    target_text = Column(Text, nullable=False)
    language = Column(String(5), nullable=False, default="en")
    created_at = Column(
        DateTime(timezone=True),
        nullable=False,
        server_default=func.now(),
        default=lambda: datetime.now(timezone.utc),
    )


class TextPart(Base):
    """A single atomic sub-task extracted from a compound task."""

    __tablename__ = "text_parts"

    id = Column(Integer, primary_key=True, autoincrement=True)
    task_id = Column(
        UUID(as_uuid=True),
        ForeignKey("tasks.id", ondelete="CASCADE"),
        nullable=False,
        index=True,
    )
    part_index = Column(Integer, nullable=False)
    text = Column(Text, nullable=False)

    task = relationship("Task", back_populates="parts")


class MergeResult(Base):
    """
    Aggregated split result for a task.

    Stores the full model output (sub-tasks joined with <sep>)
    alongside metadata such as detected language and beam score.
    """

    __tablename__ = "merge_results"

    id = Column(Integer, primary_key=True, autoincrement=True)
    task_id = Column(
        UUID(as_uuid=True),
        ForeignKey("tasks.id", ondelete="CASCADE"),
        nullable=False,
        unique=True,
        index=True,
    )
    merged_text = Column(Text, nullable=False)
    language = Column(String(5), nullable=True)
    created_at = Column(
        DateTime(timezone=True),
        nullable=False,
        server_default=func.now(),
        default=lambda: datetime.now(timezone.utc),
    )

    task = relationship("Task", back_populates="merge_result")


# ── Helpers ─────────────────────────────────────────────────────

async def init_db() -> None:
    """Create all tables (for local development / first run)."""
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)
        await conn.execute(text("ALTER TABLE tasks ADD COLUMN IF NOT EXISTS user_id UUID"))
        await conn.execute(text("CREATE INDEX IF NOT EXISTS ix_tasks_user_id ON tasks (user_id)"))


async def get_session() -> AsyncSession:
    """Dependency for FastAPI — yields an async session."""
    async with async_session() as session:
        yield session
