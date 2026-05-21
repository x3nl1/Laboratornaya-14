"""End-to-end тест pipeline: JSONL → Parquet → графики."""
from __future__ import annotations

import json
from pathlib import Path

import polars as pl

from python_analyzer.main import run


def _row(meter_id: str, hour: int, power: float) -> dict:
    return {
        "meter_id": meter_id,
        "window_start": f"2026-05-21T{hour:02d}:00:00Z",
        "window_end": f"2026-05-21T{hour:02d}:00:10Z",
        "count": 10,
        "avg_power_kw": power,
        "min_power_kw": power - 0.2,
        "max_power_kw": power + 0.2,
        "sum_kwh": power * 10 / 3600,
        "avg_voltage": 220.5,
    }


def test_pipeline_produces_parquet_and_plots(tmp_path: Path) -> None:
    jsonl = tmp_path / "agg.jsonl"
    rows = [
        _row(f"METER-{m:04d}", h, 2.0 + m * 0.5 + h * 0.05)
        for m in range(3)
        for h in range(24)
    ]
    jsonl.write_text("\n".join(json.dumps(r) for r in rows), encoding="utf-8")

    parquet = tmp_path / "agg.parquet"
    plots = tmp_path / "plots"
    run(jsonl, parquet, plots)

    assert parquet.exists()
    df = pl.read_parquet(parquet)
    assert df.height == 3 * 24

    expected = {
        "power_timeline.html",
        "power_histogram.png",
        "total_kwh.html",
        "hourly_heatmap.png",
    }
    assert {p.name for p in plots.iterdir()} >= expected
