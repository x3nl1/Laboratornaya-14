"""Агрегация и SQL-анализ через Polars и DuckDB."""
from __future__ import annotations

import time
from dataclasses import dataclass
from pathlib import Path

import duckdb
import polars as pl


@dataclass
class TimingResult:
    """Замер времени анализа на одном движке."""

    engine: str
    seconds: float
    rows: int


def aggregate_by_meter(df: pl.DataFrame) -> pl.DataFrame:
    """Группировка по meter_id с вычислением SUM/AVG/MIN/MAX/COUNT.

    Это задание №6 средней сложности — вывод сводки в табличном виде.
    """
    if df.height == 0:
        return pl.DataFrame(
            schema={
                "meter_id": pl.Utf8,
                "windows": pl.Int64,
                "avg_power": pl.Float64,
                "min_power": pl.Float64,
                "max_power": pl.Float64,
                "total_kwh": pl.Float64,
                "avg_voltage": pl.Float64,
            }
        )
    return (
        df.group_by("meter_id")
        .agg(
            [
                pl.len().alias("windows"),
                pl.col("avg_power_kw").mean().alias("avg_power"),
                pl.col("min_power_kw").min().alias("min_power"),
                pl.col("max_power_kw").max().alias("max_power"),
                pl.col("sum_kwh").sum().alias("total_kwh"),
                pl.col("avg_voltage").mean().alias("avg_voltage"),
            ]
        )
        .sort("total_kwh", descending=True)
    )


def hourly_load(df: pl.DataFrame) -> pl.DataFrame:
    """Средняя мощность по часам суток."""
    if df.height == 0:
        return pl.DataFrame(
            schema={"hour": pl.Int8, "avg_power": pl.Float64, "samples": pl.Int64}
        )
    return (
        df.with_columns(pl.col("window_start").dt.hour().alias("hour"))
        .group_by("hour")
        .agg(
            [
                pl.col("avg_power_kw").mean().alias("avg_power"),
                pl.len().alias("samples"),
            ]
        )
        .sort("hour")
    )


def duckdb_summary(parquet_path: str | Path) -> pl.DataFrame:
    """Тот же отчёт, но через DuckDB SQL.

    Это задание №8 средней сложности — сравнение производительности.  Вход —
    Parquet-файл (DuckDB читает его столбцово, без полной загрузки в RAM).
    """
    sql = f"""
        SELECT
            meter_id,
            COUNT(*)                                      AS windows,
            AVG(avg_power_kw)                             AS avg_power,
            MIN(min_power_kw)                             AS min_power,
            MAX(max_power_kw)                             AS max_power,
            SUM(sum_kwh)                                  AS total_kwh,
            quantile_cont(avg_power_kw, 0.5)              AS median_power
        FROM read_parquet('{parquet_path}')
        GROUP BY meter_id
        ORDER BY total_kwh DESC
    """
    arrow_table = duckdb.sql(sql).arrow()
    return pl.from_arrow(arrow_table)  # type: ignore[return-value]


def time_engine(name: str, fn) -> TimingResult:
    """Замерить время выполнения функции, не зависящей от аргументов."""
    t0 = time.perf_counter()
    result = fn()
    elapsed = time.perf_counter() - t0
    rows = result.height if isinstance(result, pl.DataFrame) else len(result)
    return TimingResult(engine=name, seconds=elapsed, rows=rows)
