"""Чистые функции для дашборда — не зависят от Streamlit и тестируемы.

Здесь лежит вся вычислительная логика: подсчёт KPI, фильтрация по
последним N окнам и т.д.  Streamlit-обёртки в ``dashboard.py`` только
рендерят то, что считают эти функции.
"""
from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

import polars as pl


@dataclass
class DashboardKPIs:
    """KPI для верхней панели дашборда."""

    total_power_kw: float
    active_meters: int
    peak_power_kw: float
    last_window_end: datetime | None

    def is_empty(self) -> bool:
        return self.active_meters == 0


def compute_kpis(df: pl.DataFrame) -> DashboardKPIs:
    """Посчитать KPI из DataFrame агрегатов."""
    if df.height == 0:
        return DashboardKPIs(0.0, 0, 0.0, None)
    return DashboardKPIs(
        total_power_kw=float(df["avg_power_kw"].sum()),
        active_meters=int(df["meter_id"].n_unique()),
        peak_power_kw=float(df["max_power_kw"].max()),
        last_window_end=df["window_end"].max(),
    )


def last_n_windows(df: pl.DataFrame, n: int) -> pl.DataFrame:
    """Взять окна с N последних значений window_start.

    Полезно, чтобы дашборд показывал "последние 30 окон" вместо всей истории.
    """
    if df.height == 0 or n <= 0:
        return df
    starts = df["window_start"].unique().sort(descending=True).head(n)
    return df.filter(pl.col("window_start").is_in(starts.implode()))
