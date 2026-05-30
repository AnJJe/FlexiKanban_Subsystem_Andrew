"""
FlexiKanban — Generation parameter tuning script.

Runs a set of test tasks through the T5 model with different combinations
of decoding parameters (num_beams, temperature, top_p, etc.) and displays
the results side-by-side so the developer can pick the best configuration
for inference.py.

Usage
-----
    # Test English model with built-in sample tasks
    python -m ml.tune_generation --lang en

    # Test Russian model
    python -m ml.tune_generation --lang ru

    # Enter tasks manually instead of using built-in samples
    python -m ml.tune_generation --lang en --interactive

    # Save results to CSV for later analysis
    python -m ml.tune_generation --lang en --output results_en.csv
"""

from __future__ import annotations

import argparse
import csv
import itertools
import sys
import time
from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional

import torch
from loguru import logger
from transformers import AutoModelForSeq2SeqLM, AutoTokenizer

from config import settings

# ── Built-in sample tasks ────────────────────────────────────────

SAMPLE_TASKS_EN = [
    "Design the database schema and write migration scripts",
    "Implement user authentication and add role-based access control",
    "Set up CI/CD pipeline and configure automated testing",
    "Refactor the payment module and add Stripe integration",
    "Create REST API endpoints and write OpenAPI documentation",
    "Optimize database queries and add caching layer",
    "Write unit tests for the service layer and integration tests for the API",
    "Deploy to staging environment and run smoke tests",
]

SAMPLE_TASKS_RU = [
    "Спроектировать схему базы данных и написать миграции",
    "Реализовать аутентификацию пользователей и добавить контроль доступа по ролям",
    "Настроить CI/CD пайплайн и сконфигурировать автоматическое тестирование",
    "Рефакторинг модуля оплаты и интеграция со Stripe",
    "Создать REST API эндпоинты и написать документацию OpenAPI",
    "Оптимизировать запросы к базе данных и добавить кэширование",
    "Написать юнит-тесты для сервисного слоя и интеграционные тесты для API",
    "Развернуть на staging окружении и провести smoke тесты",
]

# ── Parameter grid ───────────────────────────────────────────────

PARAM_GRID: Dict[str, List[Any]] = {
    "num_beams":            [1, 4, 6],
    "do_sample":            [False, True],
    "temperature":          [0.2, 0.4, 0.7, 1.0],
    "top_p":                [0.8, 0.9, 0.95],
    "top_k":                [0, 30, 50],
    "repetition_penalty":   [1.0, 1.05, 1.1],
    "length_penalty":       [0.8, 1.0, 1.2],
    "no_repeat_ngram_size": [0, 2, 3],
}


@dataclass
class RunResult:
    """Stores one grid-run result."""
    combo_id: int
    params: Dict[str, Any]
    task_input: str
    raw_output: str
    subtasks: List[str]
    num_subtasks: int
    has_duplicates: bool
    inference_time_ms: float


def build_valid_combos() -> List[Dict[str, Any]]:
    """Generate all valid parameter combinations, filtering out nonsensical ones."""
    keys = list(PARAM_GRID.keys())
    combos: List[Dict[str, Any]] = []

    for values in itertools.product(*PARAM_GRID.values()):
        combo = dict(zip(keys, values))

        # When do_sample=False, sampling params are irrelevant — fix to defaults
        if not combo["do_sample"]:
            combo["temperature"] = 1.0  # ignored by HF but set for clarity
            combo["top_p"] = 1.0
            combo["top_k"] = 0

        # Deduplicate combos that become identical after fixing
        if combo not in combos:
            combos.append(combo)

    return combos


def load_model(lang: str):
    """Load tokenizer and model for the given language."""
    model_path = settings.model_en_path if lang == "en" else settings.model_ru_path
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")

    logger.info("Loading model from {} ...", model_path)
    tokenizer = AutoTokenizer.from_pretrained(model_path)
    model = AutoModelForSeq2SeqLM.from_pretrained(model_path)

    if settings.use_quantization and device.type == "cpu":
        model = torch.quantization.quantize_dynamic(
            model, {torch.nn.Linear}, dtype=torch.qint8,
        )
        logger.info("INT8 dynamic quantization applied")

    model.to(device)
    model.eval()
    logger.info("Model ready: lang={}  device={}", lang, device)
    return tokenizer, model, device


def run_inference(
    tokenizer,
    model,
    device: torch.device,
    texts: List[str],
    params: Dict[str, Any],
) -> tuple[List[str], float]:
    """Run model.generate with the given params. Returns (decoded_outputs, time_ms)."""
    import re

    encodings = tokenizer(
        texts,
        max_length=settings.max_input_length,
        padding=True,
        truncation=True,
        return_tensors="pt",
    ).to(device)

    gen_kwargs: Dict[str, Any] = {
        "input_ids": encodings["input_ids"],
        "attention_mask": encodings["attention_mask"],
        "max_length": settings.generation_max_length,
        "num_beams": params["num_beams"],
        "do_sample": params["do_sample"],
        "repetition_penalty": params["repetition_penalty"],
        "length_penalty": params["length_penalty"],
        "early_stopping": True,
    }

    if params["no_repeat_ngram_size"] > 0:
        gen_kwargs["no_repeat_ngram_size"] = params["no_repeat_ngram_size"]

    if params["do_sample"]:
        gen_kwargs["temperature"] = params["temperature"]
        gen_kwargs["top_p"] = params["top_p"]
        if params["top_k"] > 0:
            gen_kwargs["top_k"] = params["top_k"]

    start = time.perf_counter()
    with torch.no_grad():
        generated_ids = model.generate(**gen_kwargs)
    elapsed_ms = (time.perf_counter() - start) * 1000

    decoded = tokenizer.batch_decode(generated_ids, skip_special_tokens=True)

    results = []
    for output_text in decoded:
        cleaned = re.sub(r'\s+<?sep>?\s+', ' <sep> ', output_text, flags=re.IGNORECASE)
        results.append(cleaned)

    return results, elapsed_ms


def parse_subtasks(raw_output: str) -> List[str]:
    """Split raw model output on <sep> into subtask list."""
    return [p.strip() for p in raw_output.split("<sep>") if p.strip()]


def collect_interactive_tasks() -> List[str]:
    """Prompt the user to enter tasks interactively."""
    print("\nEnter tasks one per line (empty line to finish):")
    tasks = []
    while True:
        try:
            line = input("  > ").strip()
        except (EOFError, KeyboardInterrupt):
            break
        if not line:
            break
        tasks.append(line)
    if not tasks:
        print("No tasks entered, exiting.")
        sys.exit(0)
    return tasks


def format_params_short(params: Dict[str, Any]) -> str:
    """One-line summary of key params."""
    parts = [f"beams={params['num_beams']}"]
    if params["do_sample"]:
        parts.append(f"sample T={params['temperature']} p={params['top_p']} k={params['top_k']}")
    else:
        parts.append("greedy/beam")
    parts.append(f"rep={params['repetition_penalty']}")
    parts.append(f"len={params['length_penalty']}")
    if params["no_repeat_ngram_size"] > 0:
        parts.append(f"nogram={params['no_repeat_ngram_size']}")
    return "  ".join(parts)


def print_results(results: List[RunResult], combo_count: int) -> None:
    """Print results grouped by parameter combo."""
    current_combo = -1

    for r in results:
        if r.combo_id != current_combo:
            current_combo = r.combo_id
            print(f"\n{'='*90}")
            print(f"  Combo {r.combo_id + 1}/{combo_count}:  {format_params_short(r.params)}")
            print(f"{'='*90}")

        dup_mark = " [DUP!]" if r.has_duplicates else ""
        print(f"  Input:  {r.task_input}")
        print(f"  Output: {r.raw_output}")
        print(f"  Split:  {r.subtasks}  ({r.num_subtasks} parts, {r.inference_time_ms:.0f}ms){dup_mark}")
        print()


def save_csv(results: List[RunResult], path: str) -> None:
    """Save all results to a CSV file."""
    with open(path, "w", newline="", encoding="utf-8") as f:
        writer = csv.writer(f)
        writer.writerow([
            "combo_id", "num_beams", "do_sample", "temperature", "top_p",
            "top_k", "repetition_penalty", "length_penalty", "no_repeat_ngram_size",
            "input", "raw_output", "subtasks", "num_subtasks",
            "has_duplicates", "inference_time_ms",
        ])
        for r in results:
            writer.writerow([
                r.combo_id,
                r.params["num_beams"],
                r.params["do_sample"],
                r.params["temperature"],
                r.params["top_p"],
                r.params["top_k"],
                r.params["repetition_penalty"],
                r.params["length_penalty"],
                r.params["no_repeat_ngram_size"],
                r.task_input,
                r.raw_output,
                " | ".join(r.subtasks),
                r.num_subtasks,
                r.has_duplicates,
                f"{r.inference_time_ms:.1f}",
            ])
    print(f"\nResults saved to {path}")


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Tune T5 generation/decoding parameters for FlexiKanban",
    )
    parser.add_argument(
        "--lang", choices=["en", "ru"], default="en",
        help="Language model to test (default: en)",
    )
    parser.add_argument(
        "--interactive", action="store_true",
        help="Enter test tasks manually instead of using built-in samples",
    )
    parser.add_argument(
        "--output", type=str, default=None,
        help="Save results to CSV file (e.g. --output results.csv)",
    )
    parser.add_argument(
        "--max-combos", type=int, default=None,
        help="Limit the number of parameter combos to test (for quick runs)",
    )
    args = parser.parse_args()

    # -- Collect tasks --
    if args.interactive:
        raw_tasks = collect_interactive_tasks()
    else:
        raw_tasks = SAMPLE_TASKS_EN if args.lang == "en" else SAMPLE_TASKS_RU

    # Prepend the training prefix
    tasks = [f"kanban split: {t}" for t in raw_tasks]

    # -- Build parameter combos --
    combos = build_valid_combos()
    if args.max_combos:
        combos = combos[:args.max_combos]

    print(f"\nLanguage: {args.lang}")
    print(f"Tasks:    {len(tasks)}")
    print(f"Combos:   {len(combos)}")
    print(f"Total runs: {len(tasks) * len(combos)}")

    # -- Load model --
    tokenizer, model, device = load_model(args.lang)

    # -- Run grid --
    all_results: List[RunResult] = []

    for combo_idx, params in enumerate(combos):
        logger.info(
            "Combo {}/{}: {}",
            combo_idx + 1, len(combos), format_params_short(params),
        )

        raw_outputs, elapsed_ms = run_inference(
            tokenizer, model, device, tasks, params,
        )
        per_task_ms = elapsed_ms / len(tasks)

        for task_text, raw_output in zip(raw_tasks, raw_outputs):
            subtasks = parse_subtasks(raw_output)
            has_dups = len(subtasks) != len(set(s.lower() for s in subtasks))

            all_results.append(RunResult(
                combo_id=combo_idx,
                params=params,
                task_input=task_text,
                raw_output=raw_output,
                subtasks=subtasks,
                num_subtasks=len(subtasks),
                has_duplicates=has_dups,
                inference_time_ms=per_task_ms,
            ))

    # -- Output --
    print_results(all_results, len(combos))

    # -- Summary --
    print(f"\n{'='*90}")
    print("  SUMMARY")
    print(f"{'='*90}")
    for combo_idx, params in enumerate(combos):
        combo_results = [r for r in all_results if r.combo_id == combo_idx]
        avg_subtasks = sum(r.num_subtasks for r in combo_results) / len(combo_results)
        dup_count = sum(1 for r in combo_results if r.has_duplicates)
        avg_time = sum(r.inference_time_ms for r in combo_results) / len(combo_results)
        print(
            f"  [{combo_idx + 1:3d}] {format_params_short(params):60s}  "
            f"avg_parts={avg_subtasks:.1f}  dups={dup_count}  avg_ms={avg_time:.0f}"
        )

    if args.output:
        save_csv(all_results, args.output)

    print("\nDone. Review outputs above and update inference.py with the best combo.")


if __name__ == "__main__":
    main()
