"""
FlexiKanban — ML data pipeline.

Loads the pre-exported CSV datasets, tokenises them with the appropriate
Hugging Face AutoTokenizer (flan-t5 for EN, ruT5 for RU), and returns
ready-to-use PyTorch DataLoaders with proper padding and attention masks.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Dict, List

import pandas as pd
import torch
from torch.utils.data import DataLoader, Dataset, random_split
from transformers import AutoTokenizer

from config import settings


# ── Dataset ─────────────────────────────────────────────────────

class KanbanSplitDataset(Dataset):
    """
    A map-style PyTorch dataset backed by a pandas DataFrame.

    Each item returns a dict with keys:
        input_ids, attention_mask, labels
    already truncated / padded to the configured max lengths.
    """

    def __init__(
        self,
        df: pd.DataFrame,
        tokenizer: AutoTokenizer,
        max_input_length: int = settings.max_input_length,
        max_target_length: int = settings.max_target_length,
    ) -> None:
        # Pre-tokenize all examples once to avoid repeated work across epochs
        self.examples: List[Dict[str, torch.Tensor]] = []
        pad_id = tokenizer.pad_token_id

        for idx in range(len(df)):
            src = df["input_text"].iloc[idx]
            tgt = df["target_text"].iloc[idx]

            source = tokenizer(
                src,
                max_length=max_input_length,
                padding="max_length",
                truncation=True,
                return_tensors="pt",
            )

            target = tokenizer(
                tgt,
                max_length=max_target_length,
                padding="max_length",
                truncation=True,
                return_tensors="pt",
            )

            labels = target["input_ids"].squeeze()
            labels[labels == pad_id] = -100

            self.examples.append({
                "input_ids": source["input_ids"].squeeze(),
                "attention_mask": source["attention_mask"].squeeze(),
                "labels": labels,
            })

    def __len__(self) -> int:
        return len(self.examples)

    def __getitem__(self, idx: int) -> Dict[str, torch.Tensor]:
        return self.examples[idx]


# ── Collate function ───────────────────────────────────────────

@dataclass
class Seq2SeqCollator:
    """Stacks pre-padded tensors into a batch dict."""

    def __call__(self, features: List[Dict[str, torch.Tensor]]) -> Dict[str, torch.Tensor]:
        return {
            key: torch.stack([f[key] for f in features])
            for key in features[0]
        }


# ── Public helpers ──────────────────────────────────────────────

def load_tokenizer(lang: str) -> AutoTokenizer:
    """Return the tokenizer for the given language ('en' or 'ru')."""
    model_name = settings.model_en_name if lang == "en" else settings.model_ru_name
    tokenizer = AutoTokenizer.from_pretrained(model_name)
    return tokenizer


def load_csv(lang: str, dataset_path: str | None = None) -> pd.DataFrame:
    """Load the CSV for the given language and perform basic validation."""
    path = dataset_path or (settings.dataset_en_path if lang == "en" else settings.dataset_ru_path)
    df = pd.read_csv(path)
    assert "input_text" in df.columns, f"Column 'input_text' not found in {path}"
    assert "target_text" in df.columns, f"Column 'target_text' not found in {path}"
    df = df.dropna(subset=["input_text", "target_text"]).reset_index(drop=True)
    return df


def build_dataloaders(
    lang: str,
    train_ratio: float = 0.9,
    seed: int = settings.seed,
    dataset_path: str | None = None,
) -> tuple[DataLoader, DataLoader, AutoTokenizer]:
    """
    End-to-end helper: CSV → tokenised DataLoaders.

    Returns
    -------
    train_loader : DataLoader
    val_loader   : DataLoader
    tokenizer    : AutoTokenizer
    """
    tokenizer = load_tokenizer(lang)
    df = load_csv(lang, dataset_path=dataset_path)

    dataset = KanbanSplitDataset(df, tokenizer)

    # Deterministic train/val split
    generator = torch.Generator().manual_seed(seed)
    train_size = int(len(dataset) * train_ratio)
    val_size = len(dataset) - train_size
    train_ds, val_ds = random_split(dataset, [train_size, val_size], generator=generator)

    collator = Seq2SeqCollator()

    train_loader = DataLoader(
        train_ds,
        batch_size=settings.train_batch_size,
        shuffle=True,
        collate_fn=collator,
        num_workers=0,
        pin_memory=True,
    )
    val_loader = DataLoader(
        val_ds,
        batch_size=settings.eval_batch_size,
        shuffle=False,
        collate_fn=collator,
        num_workers=0,
        pin_memory=True,
    )

    return train_loader, val_loader, tokenizer
