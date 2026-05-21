"""Клиент Arrow IPC: загружает агрегаты с Go-сервера в Polars без построчного JSON-парсинга.

Используется для задания №3 (повышенный уровень) — сравнение Arrow vs JSON.
"""
from __future__ import annotations

import io
import time
from dataclasses import dataclass

import polars as pl
import pyarrow as pa
import pyarrow.ipc as ipc
import requests


@dataclass
class FetchResult:
    """Результат одного забора данных."""

    bytes_received: int
    seconds: float
    rows: int
    df: pl.DataFrame


def fetch_arrow(url: str, timeout: float = 30.0) -> FetchResult:
    """Скачать Arrow IPC stream с указанного URL и собрать в Polars DataFrame."""
    t0 = time.perf_counter()
    resp = requests.get(url, timeout=timeout, stream=True)
    resp.raise_for_status()
    payload = resp.content
    reader = ipc.RecordBatchStreamReader(io.BytesIO(payload))
    table = reader.read_all()
    df = pl.from_arrow(table)
    if not isinstance(df, pl.DataFrame):
        # на случай, если Arrow вернул несколько чанков — Polars иногда отдаёт LazyFrame
        df = pl.DataFrame(table.to_pydict())
    return FetchResult(
        bytes_received=len(payload),
        seconds=time.perf_counter() - t0,
        rows=df.height,
        df=df,
    )


def fetch_jsonl(url: str, timeout: float = 30.0) -> FetchResult:
    """Скачать JSONL поток для сравнения с Arrow."""
    t0 = time.perf_counter()
    resp = requests.get(url, timeout=timeout)
    resp.raise_for_status()
    payload = resp.content
    df = pl.read_ndjson(io.BytesIO(payload))
    return FetchResult(
        bytes_received=len(payload),
        seconds=time.perf_counter() - t0,
        rows=df.height,
        df=df,
    )


def decode_arrow_bytes(buf: bytes) -> pl.DataFrame:
    """Распаковать готовый Arrow IPC-payload (для тестов без HTTP)."""
    reader = ipc.RecordBatchStreamReader(pa.py_buffer(buf))
    table = reader.read_all()
    df = pl.from_arrow(table)
    if not isinstance(df, pl.DataFrame):
        df = pl.DataFrame(table.to_pydict())
    return df
