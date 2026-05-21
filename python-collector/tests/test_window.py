from __future__ import annotations

from datetime import datetime, timezone

from python_collector.meter import MeterEvent
from python_collector.window import TumblingWindow


def _ev(meter_id: str, p: float, v: float = 220.0) -> MeterEvent:
    return MeterEvent(meter_id=meter_id, voltage=v, current=0.0, power_kw=p, timestamp="2026-05-21T12:00:00Z")


def test_flush_empty_window_returns_empty_list() -> None:
    w = TumblingWindow(datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc), 10.0)
    assert w.flush() == []


def test_flush_aggregates_one_meter() -> None:
    w = TumblingWindow(datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc), 10.0)
    w.add(_ev("METER-0001", 2.0))
    w.add(_ev("METER-0001", 4.0))
    [a] = w.flush()
    assert a.count == 2
    assert a.avg_power_kw == 3.0
    assert a.min_power_kw == 2.0
    assert a.max_power_kw == 4.0


def test_flush_advances_window_start() -> None:
    start = datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc)
    w = TumblingWindow(start, 5.0)
    w.add(_ev("M1", 1.0))
    w.flush()
    assert (w.start - start).total_seconds() == 5.0


def test_truncate_to_aligns_on_boundary() -> None:
    raw = datetime(2026, 5, 21, 12, 0, 7, 123, tzinfo=timezone.utc)
    aligned = TumblingWindow.truncate_to(raw, 10.0)
    assert aligned.second == 0
    assert aligned.microsecond == 0
