"""Чтение JSONL-вывода Go-сборщика в Polars DataFrame."""
from __future__ import annotations

import json
from pathlib import Path
from typing import Iterable

import polars as pl


SCHEMA: dict[str, pl.DataType] = {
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


def read_jsonl(path: str | Path) -> pl.DataFrame:
    """Прочитать JSONL-файл с агрегатами в DataFrame.

    Использует Polars-нативный ``read_ndjson``, который быстрее ручного
    чтения построчно.  Если файл не существует, возвращается пустой
    DataFrame со схемой :data:`SCHEMA`.
    """
    p = Path(path)
    if not p.exists() or p.stat().st_size == 0:
        return pl.DataFrame(schema=SCHEMA)
    df = pl.read_ndjson(p)
    return _coerce_schema(df)


def read_jsonl_lines(lines: Iterable[str]) -> pl.DataFrame:
    """Прочитать DataFrame из итерабельной последовательности JSON-строк.

    Удобно для тестов: можно передать прямо строки без файла.
    """
    rows = [json.loads(line) for line in lines if line.strip()]
    if not rows:
        return pl.DataFrame(schema=SCHEMA)
    df = pl.from_dicts(rows)
    return _coerce_schema(df)


def _coerce_schema(df: pl.DataFrame) -> pl.DataFrame:
    """Привести типы колонок к ожидаемой схеме.

    Polars читает даты как строки, поэтому конвертируем явно.  Несуществующие
    колонки пропускаем — это даёт устойчивость к версиям сборщика.
    """
    casts = []
    for name, dtype in SCHEMA.items():
        if name not in df.columns:
            continue
        if dtype == pl.Datetime("us", "UTC"):
            casts.append(
                pl.col(name).str.to_datetime(time_unit="us", time_zone="UTC")
                if df.schema[name] == pl.Utf8
                else pl.col(name).cast(dtype)
            )
        else:
            casts.append(pl.col(name).cast(dtype))
    return df.with_columns(casts)
