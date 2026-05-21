"""Юнит-тесты для чистых функций дашборда."""
from __future__ import annotations

import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

import polars as pl
import pytest

# Добавляем папку модуля в sys.path, чтобы можно было запускать pytest из любого места.
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from dashboard_logic import compute_kpis, last_n_windows  # noqa: E402


def _build_df(meters: int = 3, windows: int = 4) -> pl.DataFrame:
    base = datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc)
    rows = []
    for w in range(windows):
        start = base + timedelta(seconds=10 * w)
        for m in range(meters):
            rows.append(
                {
                    "meter_id": f"METER-{m:04d}",
                    "window_start": start,
                    "window_end": start + timedelta(seconds=10),
                    "count": 5,
                    "avg_power_kw": 1.0 + m,
                    "min_power_kw": 0.5 + m,
                    "max_power_kw": 1.5 + m + w * 0.1,
                    "sum_kwh": 0.01,
                    "avg_voltage": 220.0,
                }
            )
    return pl.DataFrame(rows)


def test_compute_kpis_empty() -> None:
    empty = pl.DataFrame(schema={
        "meter_id": pl.Utf8,
        "window_start": pl.Datetime("us", "UTC"),
        "window_end": pl.Datetime("us", "UTC"),
        "avg_power_kw": pl.Float64,
        "max_power_kw": pl.Float64,
    })
    kpi = compute_kpis(empty)
    assert kpi.is_empty()
    assert kpi.active_meters == 0
    assert kpi.last_window_end is None


def test_compute_kpis_basic() -> None:
    df = _build_df(meters=3, windows=2)
    kpi = compute_kpis(df)
    assert kpi.active_meters == 3
    assert kpi.total_power_kw == pytest.approx((1.0 + 2.0 + 3.0) * 2)
    assert kpi.peak_power_kw == pytest.approx(1.5 + 2 + 0.1)  # m=2, w=1 → 3.6
    assert kpi.last_window_end is not None


def test_last_n_windows_filters_oldest() -> None:
    df = _build_df(meters=2, windows=5)  # 10 строк
    last2 = last_n_windows(df, 2)
    assert last2.height == 2 * 2  # последние 2 окна × 2 счётчика
    starts = last2["window_start"].unique().sort()
    assert len(starts) == 2


def test_last_n_windows_zero_returns_input() -> None:
    df = _build_df()
    assert last_n_windows(df, 0).height == df.height
