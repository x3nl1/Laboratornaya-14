"""Smoke-test полного asyncio-сборщика."""
from __future__ import annotations

import asyncio
import json
from pathlib import Path

import pytest

from python_collector.collector import Collector, Config


@pytest.mark.asyncio
async def test_collector_writes_jsonl(tmp_path: Path) -> None:
    out = tmp_path / "out.jsonl"
    cfg = Config(meters=5, tick_s=0.05, window_s=0.2, out_path=out, run_for_s=0.6)
    coll = Collector(cfg)
    await coll.run()
    assert out.exists()
    lines = out.read_text(encoding="utf-8").strip().splitlines()
    assert lines
    parsed = [json.loads(line) for line in lines]
    # должно быть несколько окон, каждое с агрегатами по 5 счётчикам.
    meters = {row["meter_id"] for row in parsed}
    assert meters == {f"METER-{i:04d}" for i in range(5)}
    assert coll.written == len(parsed)


def test_config_from_kwargs_overrides() -> None:
    cfg = Config.from_kwargs(meters=42, tick_s=2.5)
    assert cfg.meters == 42
    assert cfg.tick_s == 2.5
    assert cfg.window_s == 10.0  # дефолт остался


@pytest.fixture(scope="module")
def event_loop():
    """Замена event_loop, чтобы pytest-asyncio работал на windows-Python 3.13."""
    loop = asyncio.new_event_loop()
    yield loop
    loop.close()
