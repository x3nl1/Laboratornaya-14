"""Общие фикстуры для тестов python_analyzer."""
from __future__ import annotations

from datetime import datetime, timedelta, timezone

import polars as pl
import pytest


@pytest.fixture
def sample_df() -> pl.DataFrame:
    """Маленький датафрейм с тремя счётчиками за 4 окна."""
    base = datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc)
    rows = []
    for w in range(4):
        for m in range(3):
            start = base + timedelta(seconds=10 * w)
            end = start + timedelta(seconds=10)
            rows.append(
                {
                    "meter_id": f"METER-{m:04d}",
                    "window_start": start,
                    "window_end": end,
                    "count": 10,
                    "avg_power_kw": 2.0 + m * 0.5 + w * 0.1,
                    "min_power_kw": 1.5 + m * 0.5,
                    "max_power_kw": 3.0 + m * 0.5,
                    "sum_kwh": (2.0 + m * 0.5) * 10 / 3600,
                    "avg_voltage": 220.0 + m,
                }
            )
    return pl.DataFrame(rows)
