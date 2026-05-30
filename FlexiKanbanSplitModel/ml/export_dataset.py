"""
FlexiKanban — Data Flywheel: export reviewed production results to CSV.

Connects to the PostgreSQL database, selects all completed tasks
(status = DONE) joined with their merge_results, and writes two CSV
files — one per language — matching the training dataset format::

    input_text,target_text
    "kanban split: <original>","<sub1> <sep> <sub2> …"

Usage
-----
    # Export to ./exported/ directory
    python -m ml.export_dataset --output-dir ./exported

The administrator should review and clean the exported CSVs before
using them for fine-tuning (removing bad predictions, fixing labels).
"""

from __future__ import annotations

import argparse
import asyncio
from pathlib import Path

import pandas as pd
from loguru import logger
from sqlalchemy import select

from api.db import MergeResult, Task, TaskStatus, async_session
from config import settings  # noqa: F401 — triggers logging setup


async def _fetch_completed_pairs() -> list[dict]:
    """Return list of {input_text, target_text, language} from DB."""
    stmt = (
        select(Task.original_text, MergeResult.merged_text, MergeResult.language)
        .join(MergeResult, MergeResult.task_id == Task.id)
        .where(Task.status == TaskStatus.DONE)
    )

    rows: list[dict] = []
    async with async_session() as session:
        result = await session.execute(stmt)
        for original_text, merged_text, language in result:
            lang = (language or "en").lower()[:2]
            rows.append(
                {
                    "input_text": f"kanban split: {original_text}",
                    "target_text": merged_text,
                    "language": lang,
                }
            )
    return rows


def export(output_dir: str) -> None:
    """Export completed task results to per-language CSV files."""
    rows = asyncio.run(_fetch_completed_pairs())

    if not rows:
        logger.warning("No completed tasks found in the database. Nothing to export.")
        return

    df = pd.DataFrame(rows)
    out = Path(output_dir)
    out.mkdir(parents=True, exist_ok=True)

    for lang in ("en", "ru"):
        subset = df[df["language"] == lang].drop(columns=["language"])
        if subset.empty:
            logger.info("No '{}' results to export — skipping.", lang)
            continue
        path = out / f"exported_dataset_{lang}.csv"
        subset.to_csv(path, index=False)
        logger.success("Exported {} '{}' pairs → {}", len(subset), lang, path)


# ── CLI ──────────────────────────────────────────────────────────

def main() -> None:
    parser = argparse.ArgumentParser(
        description="Export completed DB results to CSV for fine-tuning (Data Flywheel)",
    )
    parser.add_argument(
        "--output-dir",
        type=str,
        default="./exported",
        help="Directory to write exported CSV files (default: ./exported)",
    )
    args = parser.parse_args()
    export(args.output_dir)


if __name__ == "__main__":
    main()
