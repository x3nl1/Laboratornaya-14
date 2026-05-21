from __future__ import annotations

import json
from pathlib import Path

import pytest

from python_analyzer.io_jsonl import read_jsonl, read_jsonl_lines


def _row(meter_id: str = "METER-0001") -> dict:
    return {
        "meter_id": meter_id,
        "window_start": "2026-05-21T12:00:00Z",
        "window_end": "2026-05-21T12:00:10Z",
        "count": 5,
        "avg_power_kw": 3.0,
        "min_power_kw": 2.5,
        "max_power_kw": 3.5,
        "sum_kwh": 0.0083,
        "avg_voltage": 220.4,
    }


def test_read_jsonl_lines_basic() -> None:
    df = read_jsonl_lines([json.dumps(_row("M1")), json.dumps(_row("M2"))])
    assert df.height == 2
    assert set(df.columns) >= {"meter_id", "avg_power_kw", "window_start"}


def test_read_jsonl_missing_file_returns_empty(tmp_path: Path) -> None:
    df = read_jsonl(tmp_path / "no_such.jsonl")
    assert df.height == 0
    assert "meter_id" in df.columns


def test_read_jsonl_from_disk(tmp_path: Path) -> None:
    p = tmp_path / "agg.jsonl"
    p.write_text(json.dumps(_row("M1")) + "\n" + json.dumps(_row("M2")) + "\n", encoding="utf-8")
    df = read_jsonl(p)
    assert df.height == 2
    assert df["meter_id"].to_list() == ["M1", "M2"]


def test_read_jsonl_lines_empty_input() -> None:
    df = read_jsonl_lines([])
    assert df.height == 0


@pytest.mark.parametrize("blank", ["", "   ", "\n"])
def test_read_jsonl_lines_skips_blank(blank: str) -> None:
    df = read_jsonl_lines([blank, json.dumps(_row("M1"))])
    assert df.height == 1
