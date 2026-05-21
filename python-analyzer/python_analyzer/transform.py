"""Очистка и валидация агрегатов в Polars."""
from __future__ import annotations

from dataclasses import dataclass

import polars as pl


@dataclass
class CleanReport:
    """Сводка результатов очистки.

    Используется для документирования каждого шага (требование задания
    №5 средней сложности из методички).
    """

    rows_in: int
    rows_after_dedup: int
    rows_after_drop_na: int
    rows_after_filter: int

    def lost_to_dedup(self) -> int:
        return self.rows_in - self.rows_after_dedup

    def lost_to_na(self) -> int:
        return self.rows_after_dedup - self.rows_after_drop_na

    def lost_to_filter(self) -> int:
        return self.rows_after_drop_na - self.rows_after_filter

    def as_dict(self) -> dict[str, int]:
        return {
            "rows_in": self.rows_in,
            "rows_after_dedup": self.rows_after_dedup,
            "rows_after_drop_na": self.rows_after_drop_na,
            "rows_after_filter": self.rows_after_filter,
            "lost_to_dedup": self.lost_to_dedup(),
            "lost_to_na": self.lost_to_na(),
            "lost_to_filter": self.lost_to_filter(),
        }


def clean(df: pl.DataFrame) -> tuple[pl.DataFrame, CleanReport]:
    """Очистить DataFrame: дубликаты, пропуски, диапазоны.

    Шаги:

    1. Удалить полные дубликаты (одинаковые meter_id и window_start).
    2. Отбросить строки с null'ами в ключевых полях.
    3. Отфильтровать строки с заведомо некорректными значениями
       (отрицательные мощности, неадекватное напряжение).
    """
    rows_in = df.height

    deduped = df.unique(subset=["meter_id", "window_start"], keep="first")
    rows_dedup = deduped.height

    not_null = deduped.drop_nulls(subset=["meter_id", "avg_power_kw", "avg_voltage"])
    rows_na = not_null.height

    filtered = not_null.filter(
        (pl.col("avg_power_kw") >= 0)
        & (pl.col("avg_voltage") > 100)
        & (pl.col("avg_voltage") < 300)
    )
    rows_filter = filtered.height

    report = CleanReport(
        rows_in=rows_in,
        rows_after_dedup=rows_dedup,
        rows_after_drop_na=rows_na,
        rows_after_filter=rows_filter,
    )
    return filtered, report
