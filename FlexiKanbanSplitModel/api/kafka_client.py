"""
FlexiKanban — Kafka producer / consumer helpers for the API layer.

* ``KafkaProducerClient`` — sends split requests to ``kanban.ml.split.request``.
* ``KafkaResultConsumer`` — listens to ``kanban.ml.split.result`` and dispatches
  results to registered WebSocket callbacks.
"""

from __future__ import annotations

import asyncio
import json
from typing import Awaitable, Callable, Dict

from aiokafka import AIOKafkaConsumer, AIOKafkaProducer
from loguru import logger

from config import settings

# Type alias for a callback that receives (task_id, parts, language, status, error)
ResultCallback = Callable[[str, list[str], str, str, str | None], Awaitable[None]]


class KafkaProducerClient:
    """Thin async wrapper around AIOKafkaProducer."""

    def __init__(self) -> None:
        self._producer: AIOKafkaProducer | None = None

    async def start(self) -> None:
        self._producer = AIOKafkaProducer(
            bootstrap_servers=settings.kafka_bootstrap_servers,
        )
        await self._producer.start()
        logger.info("Kafka producer started")

    async def stop(self) -> None:
        if self._producer:
            await self._producer.stop()
            logger.info("Kafka producer stopped")

    async def send_split_request(self, task_id: str, text: str) -> None:
        """Publish a split-request message."""
        payload = json.dumps({"task_id": task_id, "text": text}).encode("utf-8")
        await self._producer.send_and_wait(
            settings.kafka_topic_request,
            value=payload,
            key=task_id.encode("utf-8"),
        )
        logger.debug("Split request sent for task_id={}", task_id)


class KafkaResultConsumer:
    """
    Listens to the result topic and notifies registered callbacks.

    The API server registers per-task callbacks (WebSocket pushes)
    so that results are forwarded to the correct client.
    """

    def __init__(self) -> None:
        self._consumer: AIOKafkaConsumer | None = None
        self._callbacks: Dict[str, ResultCallback] = {}
        self._global_callback: ResultCallback | None = None
        self._running = False

    def set_global_callback(self, cb: ResultCallback) -> None:
        """Set a callback invoked for *every* result (e.g. DB update)."""
        self._global_callback = cb

    def register(self, task_id: str, callback: ResultCallback) -> None:
        self._callbacks[task_id] = callback

    def unregister(self, task_id: str) -> None:
        self._callbacks.pop(task_id, None)

    async def start(self) -> None:
        self._consumer = AIOKafkaConsumer(
            settings.kafka_topic_result,
            bootstrap_servers=settings.kafka_bootstrap_servers,
            group_id="api-result-group",
            value_deserializer=lambda v: json.loads(v.decode("utf-8")),
            auto_offset_reset="latest",
            enable_auto_commit=True,
        )
        await self._consumer.start()
        self._running = True
        logger.info("Kafka result consumer started")

    async def stop(self) -> None:
        self._running = False
        if self._consumer:
            await self._consumer.stop()
            logger.info("Kafka result consumer stopped")

    async def consume_loop(self) -> None:
        """Main loop — read results and dispatch to callbacks."""
        async for msg in self._consumer:
            if not self._running:
                break
            data = msg.value
            task_id = data["task_id"]
            parts = data["parts"]
            language = data.get("language", "en")
            status = data.get("status", "DONE")
            error = data.get("error")

            logger.info(
                "Result received: task_id={} status={}", task_id, status,
            )

            # Global callback (DB update)
            if self._global_callback:
                try:
                    await self._global_callback(
                        task_id, parts, language, status, error,
                    )
                except Exception as exc:
                    logger.error(
                        "Global callback error for task_id={}: {}", task_id, exc,
                    )

            # Per-task callback (WebSocket push)
            cb = self._callbacks.pop(task_id, None)
            if cb:
                try:
                    await cb(task_id, parts, language, status, error)
                except Exception as exc:
                    logger.error(
                        "Per-task callback error for task_id={}: {}",
                        task_id, exc,
                    )
