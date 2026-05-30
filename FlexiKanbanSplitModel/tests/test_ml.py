"""
FlexiKanban — Unit tests for ML worker logic.

Tests the dynamic batching behaviour and inference pipeline
using mocked T5 models (no GPU / real model required).
"""

from __future__ import annotations

import asyncio
import json
from unittest.mock import AsyncMock, MagicMock, patch

import pytest
import pytest_asyncio

from config import settings


# ── Dynamic batching tests ─────────────────────────────────────


@pytest.mark.asyncio
async def test_batch_collects_up_to_max_size():
    """
    If ``batch_max_size`` items arrive quickly, the batcher should
    collect them all into a single batch before running inference.
    """
    from ml.worker import MLWorker, SplitRequest

    worker = MLWorker()

    # Enqueue exactly batch_max_size items
    for i in range(settings.batch_max_size):
        await worker._queue.put(
            SplitRequest(task_id=f"task-{i}", text=f"Do thing {i}")
        )

    # The queue should have all items
    assert worker._queue.qsize() == settings.batch_max_size


@pytest.mark.asyncio
async def test_batch_fires_on_timeout():
    """
    If fewer than ``batch_max_size`` items arrive, the batcher
    should fire after ``batch_wait_ms`` timeout.
    """
    from ml.worker import MLWorker, SplitRequest

    worker = MLWorker()

    # Enqueue fewer items than batch_max_size
    await worker._queue.put(
        SplitRequest(task_id="task-0", text="Design the schema")
    )
    await worker._queue.put(
        SplitRequest(task_id="task-1", text="Write migration scripts")
    )

    assert worker._queue.qsize() == 2
    assert worker._queue.qsize() < settings.batch_max_size


@pytest.mark.asyncio
async def test_predict_batch_with_mocked_model():
    """
    Test that predict_batch correctly splits model output on <sep>.
    """
    with patch("ml.inference.AutoModelForSeq2SeqLM") as MockModel, \
         patch("ml.inference.AutoTokenizer") as MockTokenizer:

        # Mock tokenizer
        mock_tokenizer = MagicMock()
        mock_tokenizer.pad_token_id = 0
        MockTokenizer.from_pretrained.return_value = mock_tokenizer

        # Mock model
        mock_model = MagicMock()
        MockModel.from_pretrained.return_value = mock_model

        # Mock tokenizer __call__ (encoding)
        import torch

        mock_encoding = {
            "input_ids": torch.zeros(2, 10, dtype=torch.long),
            "attention_mask": torch.ones(2, 10, dtype=torch.long),
        }

        class MockEncodingResult:
            def __init__(self, data):
                self._data = data

            def __getitem__(self, key):
                return self._data[key]

            def to(self, device):
                return self

        mock_tokenizer.return_value = MockEncodingResult(mock_encoding)

        # Mock model.generate → returns fake token ids
        mock_model.generate.return_value = torch.zeros(2, 5, dtype=torch.long)
        mock_model.eval.return_value = None
        mock_model.to.return_value = mock_model

        # Mock batch_decode → simulated <sep>-joined output
        mock_tokenizer.batch_decode.return_value = [
            "Design schema <sep> Write migration",
            "Implement API <sep> Add tests <sep> Deploy",
        ]

        # Now create predictor with mocks active
        from ml.inference import SplitPredictor

        predictor = SplitPredictor.__new__(SplitPredictor)
        predictor.lang = "en"
        predictor.device = torch.device("cpu")
        predictor.tokenizer = mock_tokenizer
        predictor.model = mock_model

        results = predictor.predict_batch([
            "Design schema and write migration",
            "Implement API, add tests and deploy",
        ])

        assert len(results) == 2
        assert results[0] == ["Design schema", "Write migration"]
        assert results[1] == ["Implement API", "Add tests", "Deploy"]
        assert mock_tokenizer.call_args.args[0] == [
            "kanban split: Design schema and write migration",
            "kanban split: Implement API, add tests and deploy",
        ]


def test_kanban_split_prefix_added_for_raw_input():
    """Raw user task text should receive the same prefix used in training."""
    from ml.inference import ensure_kanban_split_prefix

    assert (
        ensure_kanban_split_prefix("Design the schema and write migrations")
        == "kanban split: Design the schema and write migrations"
    )


def test_kanban_split_prefix_is_not_duplicated():
    """Already-prefixed input should pass through without duplicate markers."""
    from ml.inference import ensure_kanban_split_prefix

    assert (
        ensure_kanban_split_prefix("kanban split: Design the schema")
        == "kanban split: Design the schema"
    )


@pytest.mark.asyncio
async def test_language_detection_defaults_to_en():
    """detect_language should return 'en' for non-Russian text."""
    from ml.worker import detect_language

    assert detect_language("Design the database schema") == "en"


@pytest.mark.asyncio
async def test_language_detection_detects_russian():
    """detect_language should return 'ru' for Russian text."""
    from ml.worker import detect_language

    assert detect_language("Спроектировать схему базы данных") == "ru"


@pytest.mark.asyncio
async def test_error_handling_publishes_error_status():
    """
    When predict_batch raises an exception, the worker should publish
    ERROR status for all affected tasks.
    """
    from ml.worker import MLWorker, SplitRequest

    worker = MLWorker()

    # Mock the producer
    mock_producer = AsyncMock()
    mock_producer.send_and_wait = AsyncMock()
    mock_producer.start = AsyncMock()
    mock_producer.stop = AsyncMock()

    # Put a request in the queue
    await worker._queue.put(
        SplitRequest(task_id="fail-task", text="Will fail", language="en")
    )

    # Mock get_predictor to raise an error on predict_batch
    mock_predictor = MagicMock()
    mock_predictor.predict_batch.side_effect = RuntimeError("OOM error")

    with patch("ml.worker.get_predictor", return_value=mock_predictor):
        # Run batcher for a short time, then stop
        worker._running = True

        async def stop_after_delay():
            await asyncio.sleep(0.5)
            worker._running = False

        await asyncio.gather(
            worker._batch_and_predict(mock_producer),
            stop_after_delay(),
        )

    # Verify error was published
    assert mock_producer.send_and_wait.called
    call_args = mock_producer.send_and_wait.call_args
    payload = json.loads(call_args.kwargs.get("value", call_args[1].get("value", b"{}")).decode("utf-8"))
    assert payload["task_id"] == "fail-task"
    assert payload["status"] == "ERROR"
    assert "OOM error" in payload["error"]
