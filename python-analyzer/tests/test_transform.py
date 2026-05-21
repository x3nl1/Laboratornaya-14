from __future__ import annotations

from datetime import datetime, timezone

import polars as pl

from python_analyzer.transform import clean


def test_clean_drops_duplicates(sample_df: pl.DataFrame) -> None:
    # Дублируем первые две строки.
    dup = pl.concat([sample_df, sample_df.head(2)])
    cleaned, report = clean(dup)
    assert report.rows_in == sample_df.height + 2
    assert cleaned.height == sample_df.height
    assert report.lost_to_dedup() == 2


def test_clean_filters_invalid_voltage() -> None:
    rows = [
        {
            "meter_id": "M1",
            "window_start": datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc),
            "window_end": datetime(2026, 5, 21, 12, 0, 10, tzinfo=timezone.utc),
            "count": 1,
            "avg_power_kw": 2.0,
            "min_power_kw": 2.0,
            "max_power_kw": 2.0,
            "sum_kwh": 0.0055,
            "avg_voltage": 50.0,  # слишком низкое
        },
        {
            "meter_id": "M2",
            "window_start": datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc),
            "window_end": datetime(2026, 5, 21, 12, 0, 10, tzinfo=timezone.utc),
            "count": 1,
            "avg_power_kw": 2.0,
            "min_power_kw": 2.0,
            "max_power_kw": 2.0,
            "sum_kwh": 0.0055,
            "avg_voltage": 220.0,
        },
    ]
    df = pl.DataFrame(rows)
    cleaned, report = clean(df)
    assert cleaned.height == 1
    assert cleaned["meter_id"].to_list() == ["M2"]
    assert report.lost_to_filter() == 1


def test_clean_report_dict(sample_df: pl.DataFrame) -> None:
    _, report = clean(sample_df)
    d = report.as_dict()
    assert "rows_in" in d
    assert d["rows_in"] == sample_df.height
    assert d["rows_after_filter"] == sample_df.height
