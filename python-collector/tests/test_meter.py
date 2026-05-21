from __future__ import annotations

from datetime import datetime, timezone

import pytest

from python_collector.meter import Generator, format_id


@pytest.mark.parametrize(
    "n,expected",
    [(0, "METER-0000"), (7, "METER-0007"), (123, "METER-0123"), (9999, "METER-9999")],
)
def test_format_id(n: int, expected: str) -> None:
    assert format_id(n) == expected


def test_generator_deterministic() -> None:
    ts = datetime(2026, 5, 21, 12, 0, 0, tzinfo=timezone.utc)
    g1 = Generator("METER-0001", seed=42)
    g2 = Generator("METER-0001", seed=42)
    a = [g1.next(ts).power_kw for _ in range(5)]
    b = [g2.next(ts).power_kw for _ in range(5)]
    assert a == b


def test_generator_voltage_range() -> None:
    g = Generator("METER-0042", seed=1)
    ts = datetime(2026, 5, 21, 0, 0, 0, tzinfo=timezone.utc)
    for i in range(500):
        e = g.next(ts.replace(minute=i % 60, hour=(i // 60) % 24))
        assert 200 <= e.voltage <= 240
        assert e.power_kw >= 0


def test_generator_daily_profile() -> None:
    """Утром в 8:00 нагрузка выше, чем в 03:00."""
    g = Generator("METER-0001", seed=7)
    base = datetime(2026, 5, 21, 0, 0, 0, tzinfo=timezone.utc)
    night = g.next(base.replace(hour=3))
    morning = g.next(base.replace(hour=8))
    assert morning.power_kw > night.power_kw
