"""Asyncio-сборщик: эмулирует группу счётчиков и пишет JSONL.

Структурно идентичен Go-версии, чтобы бенчмарки сравнивали один и тот же
сценарий (см. benchmarks/compare_go_python.py).
"""
from __future__ import annotations

import asyncio
import json
from contextlib import suppress
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Iterable

from .meter import Generator, format_id
from .window import Aggregate, TumblingWindow


@dataclass
class Config:
    meters: int = 30
    tick_s: float = 1.0
    window_s: float = 10.0
    out_path: Path = Path("data/aggregated/python_window.jsonl")
    run_for_s: float = 0.0  # 0 = бесконечно

    @classmethod
    def from_kwargs(cls, **kwargs: object) -> "Config":
        cfg = cls()
        for k, v in kwargs.items():
            if hasattr(cfg, k) and v is not None:
                setattr(cfg, k, v)
        return cfg


class Collector:
    def __init__(self, cfg: Config) -> None:
        self.cfg = cfg
        start = TumblingWindow.truncate_to(datetime.now(timezone.utc), cfg.window_s)
        self._window = TumblingWindow(start, cfg.window_s)
        self._gens: list[Generator] = [
            Generator(format_id(i), seed=i + 1) for i in range(cfg.meters)
        ]
        self._stop = asyncio.Event()
        self._written = 0

    @property
    def written(self) -> int:
        return self._written

    async def run(self) -> None:
        cfg = self.cfg
        cfg.out_path.parent.mkdir(parents=True, exist_ok=True)

        producer = asyncio.create_task(self._produce())
        flusher = asyncio.create_task(self._flush_loop())

        if cfg.run_for_s > 0:
            await asyncio.sleep(cfg.run_for_s)
            self._stop.set()
        else:
            await self._stop.wait()

        producer.cancel()
        flusher.cancel()
        for t in (producer, flusher):
            with suppress(asyncio.CancelledError):
                await t

        # финальный flush — не теряем последний батч
        await self._flush_once()

    async def _produce(self) -> None:
        while not self._stop.is_set():
            now = datetime.now(timezone.utc)
            for g in self._gens:
                self._window.add(g.next(now))
            await asyncio.sleep(self.cfg.tick_s)

    async def _flush_loop(self) -> None:
        while not self._stop.is_set():
            await asyncio.sleep(self.cfg.window_s)
            await self._flush_once()

    async def _flush_once(self) -> None:
        batch = self._window.flush()
        if not batch:
            return
        await asyncio.to_thread(self._append_jsonl, batch)
        self._written += len(batch)

    def _append_jsonl(self, batch: Iterable[Aggregate]) -> None:
        with self.cfg.out_path.open("a", encoding="utf-8") as f:
            for a in batch:
                f.write(json.dumps(a.as_dict()) + "\n")

    def stop(self) -> None:
        self._stop.set()
