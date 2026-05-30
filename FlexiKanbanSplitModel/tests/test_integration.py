"""
FlexiKanban — Integration tests using Testcontainers.

Spins up real PostgreSQL and Kafka containers, boots the FastAPI app
with ``httpx.AsyncClient``, and validates the full request flow:

1. POST /api/v1/tasks → 202 Accepted, task persisted with PENDING status.
2. Kafka receives the request message on the correct topic.
"""

from __future__ import annotations

import asyncio
import json
import os
import uuid

import pytest
import pytest_asyncio
from httpx import ASGITransport, AsyncClient
from testcontainers.kafka import KafkaContainer
from testcontainers.postgres import PostgresContainer

# ── Containers (session-scoped) ──────────────────────────────────


@pytest.fixture(scope="session")
def postgres_container():
    """Start a real PostgreSQL container for the test session."""
    with PostgresContainer(
        image="postgres:16-alpine",
        username="test",
        password="test",
        dbname="test",
    ) as pg:
        yield pg


@pytest.fixture(scope="session")
def kafka_container():
    """Start a real Kafka container for the test session."""
    with KafkaContainer(image="confluentinc/cp-kafka:7.6.0") as kf:
        yield kf


@pytest.fixture(autouse=True)
def _configure_env(postgres_container, kafka_container, monkeypatch):
    """Override settings via environment variables to point at containers."""
    # PostgreSQL
    monkeypatch.setenv("POSTGRES_USER", "test")
    monkeypatch.setenv("POSTGRES_PASSWORD", "test")
    monkeypatch.setenv("POSTGRES_HOST", postgres_container.get_container_host_ip())
    monkeypatch.setenv(
        "POSTGRES_PORT",
        str(postgres_container.get_exposed_port(5432)),
    )
    monkeypatch.setenv("POSTGRES_DB", "test")

    # Kafka
    monkeypatch.setenv(
        "KAFKA_BOOTSTRAP_SERVERS",
        kafka_container.get_bootstrap_server(),
    )

    # Reimport settings so they pick up the new env vars
    import importlib
    import config as cfg_module

    importlib.reload(cfg_module)

    # Also reload api.db so it recreates the engine with the new URL
    import api.db as db_module

    importlib.reload(db_module)


# ── App fixture ──────────────────────────────────────────────────


@pytest_asyncio.fixture
async def client():
    """
    Provide an ``httpx.AsyncClient`` wired to the FastAPI app.

    The lifespan context manager initialises the DB, Kafka producer/consumer.
    """
    # Import *after* env vars are overridden
    from api.server import app

    transport = ASGITransport(app=app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        yield ac


# ── Tests ────────────────────────────────────────────────────────


@pytest.mark.asyncio
async def test_create_task_returns_202_and_pending(client: AsyncClient):
    """POST /api/v1/tasks should return 202 with a task_id and PENDING status."""
    response = await client.post(
        "/api/v1/tasks",
        json={"text": "Design the database schema and write migration scripts"},
    )

    assert response.status_code == 202
    body = response.json()
    assert "task_id" in body
    assert body["status"] == "PENDING"

    # Validate that task_id is a valid UUID
    uuid.UUID(body["task_id"])


@pytest.mark.asyncio
async def test_get_task_returns_pending(client: AsyncClient):
    """
    After creating a task, GET should return it with PENDING status
    (the worker is not running in this test).
    """
    create_resp = await client.post(
        "/api/v1/tasks",
        json={"text": "Refactor the authentication module and add MFA support"},
    )
    task_id = create_resp.json()["task_id"]

    get_resp = await client.get(f"/api/v1/tasks/{task_id}")

    assert get_resp.status_code == 200
    body = get_resp.json()
    assert body["task_id"] == task_id
    assert body["status"] == "PENDING"
    assert body["original_text"] == "Refactor the authentication module and add MFA support"


@pytest.mark.asyncio
async def test_get_unknown_task_returns_404(client: AsyncClient):
    """GET for a non-existent task should return 404."""
    fake_id = str(uuid.uuid4())
    response = await client.get(f"/api/v1/tasks/{fake_id}")
    assert response.status_code == 404


@pytest.mark.asyncio
async def test_kafka_receives_request_message(
    client: AsyncClient,
    kafka_container,
):
    """
    After POST, verify that a message has been produced
    to the Kafka request topic.
    """
    from aiokafka import AIOKafkaConsumer
    from config import settings

    # Create a consumer to verify the message
    consumer = AIOKafkaConsumer(
        settings.kafka_topic_request,
        bootstrap_servers=kafka_container.get_bootstrap_server(),
        group_id="test-verifier",
        auto_offset_reset="earliest",
        value_deserializer=lambda v: json.loads(v.decode("utf-8")),
        consumer_timeout_ms=10_000,
    )
    await consumer.start()

    try:
        # Create a task
        resp = await client.post(
            "/api/v1/tasks",
            json={"text": "Implement caching layer for the API"},
        )
        task_id = resp.json()["task_id"]

        # Poll for the message (with timeout)
        found = False
        deadline = asyncio.get_event_loop().time() + 10
        while asyncio.get_event_loop().time() < deadline:
            batch = await consumer.getmany(timeout_ms=2000)
            for tp, messages in batch.items():
                for msg in messages:
                    if msg.value.get("task_id") == task_id:
                        assert msg.value["text"] == "Implement caching layer for the API"
                        found = True
                        break
                if found:
                    break
            if found:
                break

        assert found, "Kafka request message not found within timeout"
    finally:
        await consumer.stop()


@pytest.mark.asyncio
async def test_health_endpoint(client: AsyncClient):
    """GET /health should return 200 OK."""
    response = await client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}
