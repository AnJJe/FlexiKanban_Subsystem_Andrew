"""
FlexiKanban — Custom PyTorch training loop for T5 text-to-text models.

This module implements a **manual** training pipeline (no HuggingFace Trainer)
so that every mathematical step is explicit — a requirement for the diploma thesis.

Training stages
---------------
1. Load tokenizer & build DataLoaders  (ml.data)
2. Instantiate the pre-trained T5 model
3. Configure AdamW optimiser with weight decay
4. Apply linear warm-up + cosine-annealing LR schedule
5. Run the train/validation loop with gradient accumulation & mixed precision
6. Save the best checkpoint (lowest validation loss) with early stopping

Usage
-----
    python -m ml.train --lang en
    python -m ml.train --lang ru
"""

from __future__ import annotations

import argparse
import math
import shutil
import time
from pathlib import Path

import torch
from loguru import logger
from torch.optim import AdamW
from torch.optim.lr_scheduler import LambdaLR
from transformers import AutoModelForSeq2SeqLM

from config import settings
from ml.data import build_dataloaders, load_tokenizer

try:
    from torch.utils.tensorboard import SummaryWriter

    _HAS_TENSORBOARD = True
except ImportError:
    _HAS_TENSORBOARD = False


# ── LR schedule ─────────────────────────────────────────────────

def get_linear_warmup_cosine_scheduler(
    optimizer: AdamW,
    warmup_steps: int,
    total_steps: int,
) -> LambdaLR:
    """
    Linear warm-up for ``warmup_steps``, then cosine decay to 0.

    lr_lambda(step):
        if step < warmup_steps:
            lr = step / warmup_steps          # linear ramp
        else:
            progress = (step - warmup_steps) / (total_steps - warmup_steps)
            lr = 0.5 * (1 + cos(pi * progress))   # cosine decay
    """

    def lr_lambda(current_step: int) -> float:
        if current_step < warmup_steps:
            return current_step / max(1, warmup_steps)
        progress = (current_step - warmup_steps) / max(1, total_steps - warmup_steps)
        return 0.5 * (1.0 + math.cos(math.pi * progress))

    return LambdaLR(optimizer, lr_lambda)


# ── Helpers ──────────────────────────────────────────────────────

def _pre_download_spiece(model_name: str) -> str | None:
    """Pre-download spiece.model from the HF hub (once, before training)."""
    try:
        from huggingface_hub import hf_hub_download

        cached = hf_hub_download(repo_id=model_name, filename="spiece.model")
        logger.info("spiece.model cached from {}", model_name)
        return cached
    except Exception:
        return None


def _save_checkpoint(
    model: AutoModelForSeq2SeqLM,
    tokenizer,
    save_dir: Path,
    spiece_source: str | None,
) -> None:
    """Save model + tokenizer, ensuring spiece.model is present."""
    model.save_pretrained(save_dir)
    tokenizer.save_pretrained(save_dir)

    if spiece_source and not (save_dir / "spiece.model").exists():
        shutil.copy(spiece_source, save_dir / "spiece.model")
        logger.info("Copied spiece.model into {}", save_dir)


# ── Training ────────────────────────────────────────────────────

def train(
    lang: str,
    finetune: bool = False,
    dataset_path: str | None = None,
) -> None:
    """Full training pipeline for a single language.

    Parameters
    ----------
    lang : str
        ``"en"`` or ``"ru"``.
    finetune : bool
        If *True*, load the existing fine-tuned checkpoint instead of
        the base HuggingFace model and use a lower learning rate.
    dataset_path : str | None
        Path to a custom CSV dataset (e.g. exported production data).
        When *None*, the default training CSV is used.
    """

    # ── 0. Reproducibility ───────────────────────────────────────
    torch.manual_seed(settings.seed)
    torch.cuda.manual_seed_all(settings.seed)

    # ── 0.1 Device ───────────────────────────────────────────────
    device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
    logger.info("device = {}", device)

    # ── 1. Data ──────────────────────────────────────────────────
    train_loader, val_loader, tokenizer = build_dataloaders(
        lang, dataset_path=dataset_path,
    )

    if len(train_loader) == 0 or len(val_loader) == 0:
        raise ValueError(
            f"Empty data split: train_batches={len(train_loader)}, "
            f"val_batches={len(val_loader)}. Provide a larger dataset."
        )

    logger.info(
        "lang={}  |  train batches={}  |  val batches={}",
        lang, len(train_loader), len(val_loader),
    )

    # ── 2. Model ─────────────────────────────────────────────────
    model_name = settings.model_en_name if lang == "en" else settings.model_ru_name

    if finetune:
        checkpoint_dir = settings.model_en_path if lang == "en" else settings.model_ru_path
        logger.info("Fine-tune mode: loading checkpoint from {}", checkpoint_dir)
        model = AutoModelForSeq2SeqLM.from_pretrained(checkpoint_dir)
    else:
        model = AutoModelForSeq2SeqLM.from_pretrained(model_name)

    model.to(device)

    # ── 3. Optimiser — AdamW with decoupled weight decay ────────
    #
    #   theta_{t+1} = theta_t  -  eta * ( dL/d_theta_t  +  lambda * theta_t )
    #
    # We exclude bias and LayerNorm parameters from weight decay
    # because regularising them hurts convergence.
    no_decay = {"bias", "LayerNorm.weight"}
    param_groups = [
        {
            "params": [
                p for n, p in model.named_parameters()
                if not any(nd in n for nd in no_decay)
            ],
            "weight_decay": settings.weight_decay,
        },
        {
            "params": [
                p for n, p in model.named_parameters()
                if any(nd in n for nd in no_decay)
            ],
            "weight_decay": 0.0,
        },
    ]
    lr = settings.learning_rate * 0.1 if finetune else settings.learning_rate
    optimizer = AdamW(param_groups, lr=lr)
    if finetune:
        logger.info("Fine-tune LR = {:.2e} (10x lower)", lr)

    # ── 4. LR scheduler ─────────────────────────────────────────
    accum_steps = settings.gradient_accumulation_steps
    optimizer_steps_per_epoch = math.ceil(len(train_loader) / accum_steps)
    total_steps = optimizer_steps_per_epoch * settings.num_epochs

    warmup_steps = settings.warmup_steps
    if warmup_steps > total_steps:
        logger.warning(
            "warmup_steps ({}) > total_steps ({}); clamping to total_steps // 3",
            warmup_steps, total_steps,
        )
        warmup_steps = total_steps // 3

    scheduler = get_linear_warmup_cosine_scheduler(
        optimizer,
        warmup_steps=warmup_steps,
        total_steps=total_steps,
    )
    logger.info(
        "scheduler: warmup={}  total_optim_steps={}  accum_steps={}",
        warmup_steps, total_steps, accum_steps,
    )

    # ── 5. Mixed precision (AMP) — only on CUDA ─────────────────
    use_amp = device.type == "cuda"
    scaler = torch.amp.GradScaler("cuda", enabled=use_amp)
    if use_amp:
        logger.info("AMP enabled (float16)")

    # ── 6. TensorBoard ───────────────────────────────────────────
    save_dir = Path(settings.model_en_path if lang == "en" else settings.model_ru_path)
    save_dir.mkdir(parents=True, exist_ok=True)

    writer = None
    if _HAS_TENSORBOARD:
        tb_dir = save_dir / "runs"
        writer = SummaryWriter(log_dir=str(tb_dir))
        logger.info("TensorBoard logs → {}", tb_dir)
    else:
        logger.info("tensorboard not installed — skipping TensorBoard logging")

    # ── 7. Pre-download spiece.model ─────────────────────────────
    spiece_source = _pre_download_spiece(model_name)

    # ── 8. Training loop ─────────────────────────────────────────
    best_val_loss = float("inf")
    patience_counter = 0
    global_step = 0

    for epoch in range(1, settings.num_epochs + 1):
        # ---- Train phase ----
        model.train()
        epoch_train_loss = 0.0
        t0 = time.time()
        optimizer.zero_grad()

        for batch_idx, batch in enumerate(train_loader, 1):
            input_ids = batch["input_ids"].to(device)
            attention_mask = batch["attention_mask"].to(device)
            labels = batch["labels"].to(device)

            # Forward pass (with optional AMP autocast)
            with torch.amp.autocast(device.type, enabled=use_amp):
                outputs = model(
                    input_ids=input_ids,
                    attention_mask=attention_mask,
                    labels=labels,
                )
                loss = outputs.loss / accum_steps

            # Backward pass  —  dL/d_theta (scaled for accumulation)
            scaler.scale(loss).backward()

            epoch_train_loss += loss.item() * accum_steps  # unscaled for logging

            # Optimizer step every accum_steps batches (or at end of epoch)
            if batch_idx % accum_steps == 0 or batch_idx == len(train_loader):
                scaler.unscale_(optimizer)
                torch.nn.utils.clip_grad_norm_(model.parameters(), max_norm=1.0)

                scaler.step(optimizer)
                scaler.update()
                scheduler.step()
                optimizer.zero_grad()
                global_step += 1

            if batch_idx % 50 == 0:
                current_lr = scheduler.get_last_lr()[0]
                logger.info(
                    "epoch {}/{}  batch {}/{}  loss={:.4f}  lr={:.2e}",
                    epoch, settings.num_epochs,
                    batch_idx, len(train_loader),
                    loss.item() * accum_steps, current_lr,
                )

        avg_train_loss = epoch_train_loss / len(train_loader)
        elapsed = time.time() - t0

        # ---- Validation phase ----
        model.eval()
        epoch_val_loss = 0.0

        with torch.no_grad():
            for batch in val_loader:
                input_ids = batch["input_ids"].to(device)
                attention_mask = batch["attention_mask"].to(device)
                labels = batch["labels"].to(device)

                with torch.amp.autocast(device.type, enabled=use_amp):
                    outputs = model(
                        input_ids=input_ids,
                        attention_mask=attention_mask,
                        labels=labels,
                    )
                epoch_val_loss += outputs.loss.item()

        avg_val_loss = epoch_val_loss / len(val_loader)

        logger.info(
            "epoch {}/{}  train_loss={:.4f}  val_loss={:.4f}  time={:.1f}s",
            epoch, settings.num_epochs, avg_train_loss, avg_val_loss, elapsed,
        )

        # TensorBoard
        if writer is not None:
            writer.add_scalar("Loss/train", avg_train_loss, epoch)
            writer.add_scalar("Loss/val", avg_val_loss, epoch)
            writer.add_scalar("LR", scheduler.get_last_lr()[0], epoch)

        # ── 9. Checkpoint + early stopping ───────────────────────
        if avg_val_loss < best_val_loss:
            best_val_loss = avg_val_loss
            patience_counter = 0
            _save_checkpoint(model, tokenizer, save_dir, spiece_source)
            logger.success("Best model saved -> {}", save_dir)
        else:
            patience_counter += 1
            logger.info(
                "No improvement ({}/{})",
                patience_counter, settings.early_stopping_patience,
            )
            if patience_counter >= settings.early_stopping_patience:
                logger.info(
                    "Early stopping at epoch {} (patience={})",
                    epoch, settings.early_stopping_patience,
                )
                break

    if writer is not None:
        writer.close()

    logger.success("Finished. Best val_loss = {:.4f}", best_val_loss)


# ── CLI entry point ─────────────────────────────────────────────

def main() -> None:
    parser = argparse.ArgumentParser(description="Train FlexiKanban T5 split model")
    parser.add_argument(
        "--lang",
        type=str,
        choices=["en", "ru"],
        required=True,
        help="Language to train: 'en' (flan-t5-base) or 'ru' (rut5-base-multitask)",
    )
    parser.add_argument(
        "--finetune",
        action="store_true",
        help="Fine-tune an existing checkpoint instead of training from the base model",
    )
    parser.add_argument(
        "--dataset",
        type=str,
        default=None,
        help="Path to a custom CSV dataset (e.g. exported production data)",
    )
    args = parser.parse_args()
    train(args.lang, finetune=args.finetune, dataset_path=args.dataset)


if __name__ == "__main__":
    main()
