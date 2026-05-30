"""
FlexiKanban — Inference engine.

Loads fine-tuned T5 checkpoints, applies optional INT8 dynamic quantization
for CPU-only (edge) deployment, and exposes a clean ``predict`` /
``predict_batch`` interface used by the ML worker.

Quantization
------------
PyTorch dynamic quantization replaces ``nn.Linear`` weights with INT8
representations at runtime, reducing memory footprint ≈4× and speeding
up CPU inference significantly — at a negligible accuracy cost for
transformer models.

Usage (standalone)
------------------
    from ml.inference import SplitPredictor
    predictor = SplitPredictor(lang="en")
    print(predictor.predict("kanban split: Do X and Y"))
    # → ["Do X", "Do Y"]
"""

from __future__ import annotations

from typing import Dict, List

import torch
import re
from loguru import logger
from transformers import AutoModelForSeq2SeqLM, AutoTokenizer

from config import settings

KANBAN_SPLIT_PREFIX = "kanban split:"


def ensure_kanban_split_prefix(text: str) -> str:
    """Return text with the training-time task prefix added exactly once."""
    stripped_text = text.strip()
    if stripped_text.lower().startswith(KANBAN_SPLIT_PREFIX):
        return stripped_text

    return f"{KANBAN_SPLIT_PREFIX} {stripped_text}"


class SplitPredictor:
    """Wraps a fine-tuned T5 model for inference."""

    def __init__(self, lang: str) -> None:
        self.lang = lang
        self.device = torch.device("cuda" if torch.cuda.is_available() else "cpu")

        model_path = settings.model_en_path if lang == "en" else settings.model_ru_path
        self.tokenizer = AutoTokenizer.from_pretrained(model_path)
        self.model = AutoModelForSeq2SeqLM.from_pretrained(model_path)

        # ── INT8 dynamic quantization (CPU-only edge deployment) ──
        if settings.use_quantization and self.device.type == "cpu":
            self.model = torch.quantization.quantize_dynamic(
                self.model,
                {torch.nn.Linear},
                dtype=torch.qint8,
            )
            logger.info("INT8 dynamic quantization applied ({})", lang)

        self.model.to(self.device)
        self.model.eval()
        logger.info("Model loaded: lang={}  device={}", lang, self.device)

    # ── Single prediction ───────────────────────────────────────

    def predict(self, text: str) -> List[str]:
        """
        Split a single compound task text into atomic sub-tasks.

        Returns a list of sub-task strings.
        """
        return self.predict_batch([text])[0]

    # ── Batch prediction ────────────────────────────────────────

    def predict_batch(self, texts: List[str]) -> List[List[str]]:
        """
        Split a batch of compound task texts.

        Parameters
        ----------
        texts : list[str]
            Raw input texts (with or without the "kanban split:" prefix).

        Returns
        -------
        list[list[str]]
            For each input, a list of atomic sub-task strings.
        """
        model_inputs = [ensure_kanban_split_prefix(text) for text in texts]

        encodings = self.tokenizer(
            model_inputs,
            max_length=settings.max_input_length,
            padding=True,
            truncation=True,
            return_tensors="pt",
        ).to(self.device)

        # Per-language decoding parameters from config
        gen = settings.get_generation_params(self.lang)

        gen_kwargs = {
            "input_ids": encodings["input_ids"],
            "attention_mask": encodings["attention_mask"],
            "max_length": settings.generation_max_length,
            "num_beams": gen["num_beams"],
            "do_sample": gen["do_sample"],
            "repetition_penalty": gen["repetition_penalty"],
            "length_penalty": gen["length_penalty"],
            "early_stopping": True,
        }

        if gen["no_repeat_ngram_size"] > 0:
            gen_kwargs["no_repeat_ngram_size"] = gen["no_repeat_ngram_size"]

        if gen["do_sample"]:
            gen_kwargs["temperature"] = gen["temperature"]
            gen_kwargs["top_p"] = gen["top_p"]
            if gen["top_k"] > 0:
                gen_kwargs["top_k"] = gen["top_k"]

        with torch.no_grad():
            generated_ids = self.model.generate(**gen_kwargs)

        decoded = self.tokenizer.batch_decode(generated_ids, skip_special_tokens=True)

        results: List[List[str]] = []
        for output_text in decoded:
            # T5 иногда "съедает" скобки у неизвестных токенов. 
            # Заменяем кривые варианты (sep>, <sep, sep) окруженные пробелами на эталонный <sep>
            cleaned_text = re.sub(r'\s+<?sep>?\s+', ' <sep> ', output_text, flags=re.IGNORECASE)
            
            # Теперь сплит сработает идеально
            parts = [p.strip() for p in cleaned_text.split("<sep>") if p.strip()]
            results.append(parts)

        return results


# ── Model registry (lazy singletons) ───────────────────────────

_models: Dict[str, SplitPredictor] = {}


def get_predictor(lang: str) -> SplitPredictor:
    """Return a cached predictor for the given language."""
    if lang not in _models:
        _models[lang] = SplitPredictor(lang)
    return _models[lang]


def preload_models() -> None:
    """Pre-load both EN and RU models into memory."""
    get_predictor("en")
    get_predictor("ru")
