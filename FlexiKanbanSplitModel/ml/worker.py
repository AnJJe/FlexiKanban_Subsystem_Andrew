"""
FlexiKanban — ML Worker (Kafka consumer with dynamic batching).

Architecture
------------
1. **Kafka Consumer** reads messages from ``kanban.ml.split.request``.
2. Messages are placed into an **asyncio.Queue**.
3. A **batcher** coroutine drains the queue:
   - waits up to ``batch_wait_ms`` OR
   - collects ``batch_max_size`` items (whichever comes first).
4. The batch is split by detected language (EN / RU) and routed
   to the corresponding T5 model via ``SplitPredictor``.
5. Results are published back to ``kanban.ml.split.result`` via
   a Kafka Producer.

Usage
-----
    python -m ml.worker
"""

from __future__ import annotations

import asyncio
import json
import signal
import sys
import time
from dataclasses import dataclass, field
from typing import List

from aiokafka import AIOKafkaConsumer, AIOKafkaProducer
from langdetect import detect
from loguru import logger
from prometheus_client import Histogram, start_http_server

from config import settings
from ml.inference import get_predictor, preload_models

# ── Prometheus metrics ─────────────────────────────────────────

INFERENCE_LATENCY = Histogram(
    "worker_inference_latency_seconds",
    "Time spent in predict_batch (seconds)",
    labelnames=["language"],
    buckets=(0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0),
)

BATCH_SIZE = Histogram(
    "worker_batch_size",
    "Number of tasks bundled into a single dynamic batch",
    buckets=(1, 2, 4, 8, 16, 32),
)


# ── Data structures ─────────────────────────────────────────────

@dataclass
class SplitRequest:
    task_id: str
    text: str
    language: str | None = None


@dataclass
class SplitResult:
    task_id: str
    parts: List[str]
    language: str


# ── Language detection ──────────────────────────────────────────

def detect_language(text: str) -> str:
    """Detect language of the text. Returns 'en' or 'ru'."""
    try:
        lang = detect(text)
        return "ru" if lang == "ru" else "en"
    except Exception:
        logger.warning("Language detection failed, defaulting to 'en'")
        return "en"


# ── Worker ──────────────────────────────────────────────────────

class MLWorker:
    """Kafka consumer + dynamic batcher + inference + producer."""

    def __init__(self) -> None:
        self._queue: asyncio.Queue[SplitRequest] = asyncio.Queue()
        self._running = True

    # ── Kafka consumer coroutine ────────────────────────────────

    async def _consume(self) -> None:
        """Read messages from Kafka and enqueue them."""
        consumer = AIOKafkaConsumer(
            settings.kafka_topic_request,
            bootstrap_servers=settings.kafka_bootstrap_servers,
            group_id=settings.kafka_consumer_group,
            value_deserializer=lambda v: json.loads(v.decode("utf-8")),
            auto_offset_reset="earliest",
            enable_auto_commit=True,
        )
        await consumer.start()
        logger.info("Consumer started on {}", settings.kafka_topic_request)

        try:
            async for msg in consumer:
                if not self._running:
                    break
                data = msg.value
                req = SplitRequest(
                    task_id=data["task_id"],
                    text=data["text"],
                    language=data.get("language"),
                )
                await self._queue.put(req)
        finally:
            await consumer.stop()
            logger.info("Consumer stopped")

    # ── Dynamic batcher coroutine ───────────────────────────────

    async def _batch_and_predict(self, producer: AIOKafkaProducer) -> None:
        """
        Drain the queue with dynamic batching:
        collect up to ``batch_max_size`` items or wait ``batch_wait_ms``.
        """
        while self._running:
            batch: List[SplitRequest] = []

            # Wait for at least one item
            try:
                first = await asyncio.wait_for(
                    self._queue.get(),
                    timeout=1.0,
                )
                batch.append(first)
            except asyncio.TimeoutError:
                continue

            # Collect more items within the time window
            deadline = asyncio.get_event_loop().time() + settings.batch_wait_ms / 1000
            while len(batch) < settings.batch_max_size:
                remaining = deadline - asyncio.get_event_loop().time()
                if remaining <= 0:
                    break
                try:
                    item = await asyncio.wait_for(
                        self._queue.get(),
                        timeout=remaining,
                    )
                    batch.append(item)
                except asyncio.TimeoutError:
                    break

            if not batch:
                continue

            logger.info("Processing batch of {} items", len(batch))
            BATCH_SIZE.observe(len(batch))

            # Detect language for each request
            for req in batch:
                if req.language is None:
                    req.language = detect_language(req.text)

            # Group by language
            by_lang: dict[str, List[SplitRequest]] = {}
            for req in batch:
                by_lang.setdefault(req.language, []).append(req)

            # Run inference per language group
            results: List[SplitResult] = []
            for lang, requests in by_lang.items():
                predictor = get_predictor(lang)
                texts = [r.text for r in requests]

                try:
                    t0 = time.perf_counter()
                    predictions = predictor.predict_batch(texts)
                    INFERENCE_LATENCY.labels(language=lang).observe(
                        time.perf_counter() - t0,
                    )

                    for req, parts in zip(requests, predictions):
                        results.append(SplitResult(
                            task_id=req.task_id,
                            parts=parts,
                            language=lang,
                        ))
                except Exception as exc:
                    logger.error(
                        "Inference failed for batch (lang={}, size={}): {}",
                        lang, len(requests), exc,
                    )
                    # Publish ERROR status for every task in the failed batch
                    for req in requests:
                        error_payload = json.dumps({
                            "task_id": req.task_id,
                            "parts": [],
                            "language": lang,
                            "status": "ERROR",
                            "error": str(exc),
                        }).encode("utf-8")
                        await producer.send_and_wait(
                            settings.kafka_topic_result,
                            value=error_payload,
                            key=req.task_id.encode("utf-8"),
                        )
                    logger.warning(
                        "Published ERROR status for {} tasks", len(requests),
                    )

            # Publish successful results to Kafka
            for result in results:
                payload = json.dumps({
                    "task_id": result.task_id,
                    "parts": result.parts,
                    "language": result.language,
                    "status": "DONE",
                }).encode("utf-8")

                await producer.send_and_wait(
                    settings.kafka_topic_result,
                    value=payload,
                    key=result.task_id.encode("utf-8"),
                )

            logger.info("Published {} results", len(results))

    # ── Main entry point ────────────────────────────────────────

    async def run(self) -> None:
        """Start the worker: preload models, then run consumer + batcher."""
        # Expose Prometheus metrics on a dedicated HTTP port
        start_http_server(settings.worker_metrics_port)
        logger.info(
            "Prometheus metrics exposed on :{}", settings.worker_metrics_port,
        )

        logger.info("Preloading models …")
        preload_models()

        producer = AIOKafkaProducer(
            bootstrap_servers=settings.kafka_bootstrap_servers,
        )
        await producer.start()
        logger.info("Producer started")

        try:
            await asyncio.gather(
                self._consume(),
                self._batch_and_predict(producer),
            )
        finally:
            await producer.stop()
            logger.info("Producer stopped")

    def shutdown(self) -> None:
        self._running = False
        logger.info("Shutdown requested")


# ── CLI ─────────────────────────────────────────────────────────

def main() -> None:
    worker = MLWorker()

    loop = asyncio.new_event_loop()
    asyncio.set_event_loop(loop)

    # Graceful shutdown on SIGINT / SIGTERM
    for sig in (signal.SIGINT, signal.SIGTERM):
        try:
            loop.add_signal_handler(sig, worker.shutdown)
        except NotImplementedError:
            # Windows doesn't support add_signal_handler
            signal.signal(sig, lambda s, f: worker.shutdown())

    try:
        loop.run_until_complete(worker.run())
    finally:
        loop.close()


if __name__ == "__main__":
    main()
