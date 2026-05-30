"""
FlexiKanban — FastAPI application.

Endpoints
---------
POST /api/v1/tasks
    Submit a compound task for splitting. Returns 202 Accepted immediately.

GET  /api/v1/tasks/{task_id}
    Poll task status & result.

WS   /ws/{task_id}
    WebSocket — the server pushes the split result as soon as it is ready.

Lifecycle
---------
On startup the app:
1. Creates database tables (if they don't exist).
2. Connects to Kafka (producer + result consumer).
3. Starts the background result-consumer loop.

On shutdown everything is torn down gracefully.
"""

from __future__ import annotations

import asyncio
import json
import uuid
from contextlib import asynccontextmanager
from typing import Dict

from fastapi import FastAPI, WebSocket, WebSocketDisconnect, Depends, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from loguru import logger
from prometheus_fastapi_instrumentator import Instrumentator
from pydantic import BaseModel
from sqlalchemy import select, update

from api.db import (
    Task,
    TaskStatus,
    TextPart,
    MergeResult,
    async_session,
    init_db,
)
from api.auth import (
    AccessIdentity,
    UnauthorizedError,
    get_current_identity,
    get_websocket_identity,
)
from api.kafka_client import KafkaProducerClient, KafkaResultConsumer
from config import settings

# ── Kafka singletons (created in lifespan) ──────────────────────

kafka_producer = KafkaProducerClient()
kafka_consumer = KafkaResultConsumer()

# ── Active WebSocket connections ────────────────────────────────

ws_connections: Dict[str, WebSocket] = {}


# ── Result callback: DB update + WebSocket push ────────────────

async def on_result(
    task_id: str,
    parts: list[str],
    language: str,
    status: str = "DONE",
    error: str | None = None,
) -> None:
    """Called for every result arriving on the Kafka result topic."""
    if status == "ERROR":
        logger.error(
            "Task {} failed: {}", task_id, error or "unknown error",
        )
        # Update task status to ERROR
        async with async_session() as session:
            async with session.begin():
                await session.execute(
                    update(Task)
                    .where(Task.id == uuid.UUID(task_id))
                    .values(status=TaskStatus.ERROR, language=language)
                )

        # Push error via WebSocket
        ws = ws_connections.pop(task_id, None)
        if ws:
            try:
                await ws.send_json({
                    "task_id": task_id,
                    "status": "ERROR",
                    "error": error or "Inference failed",
                    "language": language,
                })
            except Exception:
                pass
        return

    # ── Happy path: DONE ────────────────────────────────────────
    logger.info("Task {} completed (lang={})", task_id, language)

    async with async_session() as session:
        async with session.begin():
            # Update task status
            await session.execute(
                update(Task)
                .where(Task.id == uuid.UUID(task_id))
                .values(status=TaskStatus.DONE, language=language)
            )

            # Persist individual sub-tasks
            for idx, text in enumerate(parts):
                session.add(TextPart(
                    task_id=uuid.UUID(task_id),
                    part_index=idx,
                    text=text,
                ))

            # Persist merged result
            merged = " <sep> ".join(parts)
            session.add(MergeResult(
                task_id=uuid.UUID(task_id),
                merged_text=merged,
                language=language,
            ))

    # Push to WebSocket if a client is waiting
    ws = ws_connections.pop(task_id, None)
    if ws:
        try:
            await ws.send_json({
                "task_id": task_id,
                "status": "DONE",
                "parts": parts,
                "language": language,
            })
        except Exception:
            pass


# ── Lifespan ────────────────────────────────────────────────────

@asynccontextmanager
async def lifespan(app: FastAPI):
    # Startup
    logger.info("Starting FlexiKanban API …")
    await init_db()
    await kafka_producer.start()
    kafka_consumer.set_global_callback(on_result)
    await kafka_consumer.start()
    consumer_task = asyncio.create_task(kafka_consumer.consume_loop())

    yield

    # Shutdown
    logger.info("Shutting down FlexiKanban API …")
    await kafka_consumer.stop()
    consumer_task.cancel()
    await kafka_producer.stop()


# ── App ─────────────────────────────────────────────────────────

app = FastAPI(
    title="FlexiKanban Split Service",
    version="1.0.0",
    lifespan=lifespan,
)
allowed_cors_origins = settings.get_api_cors_allowed_origins()
allowed_origin_regex = settings.api_cors_allow_origin_regex.strip() or None
if allowed_cors_origins or allowed_origin_regex:
    app.add_middleware(
        CORSMiddleware,
        allow_origins=allowed_cors_origins,
        allow_origin_regex=allowed_origin_regex,
        allow_credentials=True,
        allow_methods=["*"],
        allow_headers=["*"],
    )
    logger.info(
        "CORS enabled for split service: origins={} origin_regex={}",
        allowed_cors_origins,
        allowed_origin_regex or "",
    )

# ── Prometheus metrics (auto-instrumentation) ───────────────────

Instrumentator().instrument(app).expose(app, endpoint="/metrics")


# ── Schemas ─────────────────────────────────────────────────────

class TaskCreateRequest(BaseModel):
    text: str


class TaskCreateResponse(BaseModel):
    task_id: str
    status: str


class TaskStatusResponse(BaseModel):
    task_id: str
    status: str
    original_text: str
    language: str | None = None
    parts: list[str] | None = None
    error: str | None = None


# ── POST /api/v1/tasks ─────────────────────────────────────────

@app.post(
    "/api/v1/tasks",
    response_model=TaskCreateResponse,
    status_code=202,
)
async def create_task(
    body: TaskCreateRequest,
    identity: AccessIdentity = Depends(get_current_identity),
):
    """
    Accept a compound task, persist it, and enqueue for ML processing.
    Returns 202 Accepted immediately.
    """
    task_id = uuid.uuid4()

    # Persist to DB
    async with async_session() as session:
        async with session.begin():
            task = Task(
                id=task_id,
                user_id=identity.user_id,
                original_text=body.text,
                status=TaskStatus.PENDING,
            )
            session.add(task)

    # Push to Kafka
    await kafka_producer.send_split_request(str(task_id), body.text)

    logger.info("Task created: id={} user_id={}", task_id, identity.user_id)
    return TaskCreateResponse(task_id=str(task_id), status=TaskStatus.PENDING.value)


# ── GET /api/v1/tasks/{task_id} ─────────────────────────────────

@app.get("/api/v1/tasks/{task_id}", response_model=TaskStatusResponse)
async def get_task(
    task_id: str,
    identity: AccessIdentity = Depends(get_current_identity),
):
    """Poll the current status of a task."""
    try:
        task_uuid = uuid.UUID(task_id)
    except ValueError as exc:
        raise HTTPException(status_code=400, detail="Invalid task id") from exc

    async with async_session() as session:
        result = await session.execute(
            select(Task).where(
                Task.id == task_uuid,
                Task.user_id == identity.user_id,
            )
        )
        task = result.scalar_one_or_none()

    if not task:
        raise HTTPException(status_code=404, detail="Task not found")

    parts = None
    if task.status == TaskStatus.DONE:
        async with async_session() as session:
            result = await session.execute(
                select(TextPart)
                .where(TextPart.task_id == task.id)
                .order_by(TextPart.part_index)
            )
            parts = [tp.text for tp in result.scalars().all()]

    return TaskStatusResponse(
        task_id=str(task.id),
        status=task.status.value,
        original_text=task.original_text,
        language=task.language,
        parts=parts,
    )


# ── WebSocket /ws/{task_id} ─────────────────────────────────────

@app.websocket("/ws/{task_id}")
async def websocket_endpoint(websocket: WebSocket, task_id: str):
    """
    WebSocket endpoint. The client connects after submitting a task
    and waits for the split result to be pushed.
    """
    try:
        identity = await get_websocket_identity(websocket)
    except UnauthorizedError:
        await websocket.close(code=4401, reason="Unauthorized")
        return

    try:
        task_uuid = uuid.UUID(task_id)
    except ValueError:
        await websocket.close(code=4400, reason="Invalid task id")
        return

    async with async_session() as session:
        result = await session.execute(
            select(Task).where(
                Task.id == task_uuid,
                Task.user_id == identity.user_id,
            )
        )
        task = result.scalar_one_or_none()

    if task is None:
        await websocket.close(code=4404, reason="Task not found")
        return

    await websocket.accept()
    ws_connections[task_id] = websocket

    # Also register a per-task Kafka callback (belt-and-suspenders)
    async def ws_callback(
        tid: str,
        parts: list[str],
        language: str,
        status: str = "DONE",
        error: str | None = None,
    ) -> None:
        try:
            msg: dict = {
                "task_id": tid,
                "status": status,
                "language": language,
            }
            if status == "ERROR":
                msg["error"] = error or "Inference failed"
            else:
                msg["parts"] = parts
            await websocket.send_json(msg)
        except Exception:
            pass

    kafka_consumer.register(task_id, ws_callback)

    try:
        # Keep connection alive until client disconnects
        while True:
            await websocket.receive_text()
    except WebSocketDisconnect:
        ws_connections.pop(task_id, None)
        kafka_consumer.unregister(task_id)


# ── Health ──────────────────────────────────────────────────────

@app.get("/health")
async def health():
    return {"status": "ok"}


# ── CLI entry point ─────────────────────────────────────────────

def main() -> None:
    import uvicorn
    uvicorn.run(
        "api.server:app",
        host=settings.api_host,
        port=settings.api_port,
        reload=False,
    )


if __name__ == "__main__":
    main()
