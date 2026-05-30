# ────────────────────────────────────────────────────────────────
# FlexiKanban Split Model — Multi-stage Docker build
#
# Stage 1 (base):   shared Python dependencies
# Stage 2 (api):    lightweight FastAPI service
# Stage 3 (worker): ML inference with PyTorch CPU
# ────────────────────────────────────────────────────────────────

# ── Stage: base ─────────────────────────────────────────────────
FROM python:3.11-slim AS base

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt


# ── Stage: api ──────────────────────────────────────────────────
FROM base AS api

COPY config.py .
COPY api/ api/

EXPOSE 8000

CMD ["python", "-m", "uvicorn", "api.server:app", "--host", "0.0.0.0", "--port", "8000"]


# ── Stage: worker ───────────────────────────────────────────────
FROM base AS worker

COPY config.py .
COPY ml/ ml/

EXPOSE 9090

CMD ["python", "-m", "ml.worker"]
