from __future__ import annotations

from pathlib import Path

import polars as pl

from python_analyzer.analytics import (
    aggregate_by_meter,
    duckdb_summary,
    hourly_load,
    time_engine,
)


def test_aggregate_by_meter(sample_df: pl.DataFrame) -> None:
    agg = aggregate_by_meter(sample_df)
    assert agg.height == 3  # три разных счётчика
    assert "total_kwh" in agg.columns
    # суммы упорядочены по убыванию total_kwh
    totals = agg["total_kwh"].to_list()
    assert totals == sorted(totals, reverse=True)


def test_aggregate_empty_returns_schema() -> None:
    empty = pl.DataFrame(
        schema={
            "meter_id": pl.Utf8,
            "window_start": pl.Datetime("us", "UTC"),
            "window_end": pl.Datetime("us", "UTC"),
            "count": pl.Int64,
            "avg_power_kw": pl.Float64,
            "min_power_kw": pl.Float64,
            "max_power_kw": pl.Float64,
            "sum_kwh": pl.Float64,
            "avg_voltage": pl.Float64,
        }
    )
    agg = aggregate_by_meter(empty)
    assert agg.height == 0
    assert "total_kwh" in agg.columns


def test_hourly_load(sample_df: pl.DataFrame) -> None:
    hl = hourly_load(sample_df)
    assert hl.height >= 1
    assert "hour" in hl.columns
    assert hl["hour"].min() >= 0
    assert hl["hour"].max() <= 23


def test_duckdb_summary_round_trip(tmp_path: Path, sample_df: pl.DataFrame) -> None:
    p = tmp_path / "agg.parquet"
    sample_df.write_parquet(p)
    summary = duckdb_summary(p)
    assert summary.height == 3
    assert "median_power" in summary.columns
    # суммарный totals по DuckDB должен совпасть с Polars.
    polars_total = sample_df["sum_kwh"].sum()
    duck_total = summary["total_kwh"].sum()
    assert abs(polars_total - duck_total) < 1e-6


def test_time_engine_returns_seconds(sample_df: pl.DataFrame) -> None:
    res = time_engine("polars", lambda: aggregate_by_meter(sample_df))
    assert res.engine == "polars"
    assert res.seconds >= 0
    assert res.rows == 3
