"""Эмулятор счётчика — порт Go-версии на Python."""
from __future__ import annotations

import math
import random
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Final


@dataclass(frozen=True)
class MeterEvent:
    meter_id: str
    voltage: float
    current: float
    power_kw: float
    timestamp: str  # ISO 8601 с timezone

    def as_dict(self) -> dict[str, object]:
        return {
            "meter_id": self.meter_id,
            "voltage": self.voltage,
            "current": self.current,
            "power_kw": self.power_kw,
            "timestamp": self.timestamp,
        }


def format_id(n: int) -> str:
    """Канонический id вида ``METER-0042``."""
    return f"METER-{n:04d}"


class Generator:
    """Детерминированный генератор событий для одного счётчика.

    Тот же профиль, что и в Go: суточный синус с двумя пиками.
    """

    _DAY: Final = 24

    def __init__(self, meter_id: str, seed: int) -> None:
        self.meter_id = meter_id
        self._rng = random.Random(seed)
        self._base = 3.0 + (seed % 5)

    def next(self, ts: datetime) -> MeterEvent:
        """Сгенерировать событие в момент ``ts`` (UTC)."""
        ts = ts.astimezone(timezone.utc)
        hour = ts.hour + ts.minute / 60.0
        morning = math.exp(-((hour - 8.0) / 2.5) ** 2)
        evening = math.exp(-((hour - 19.0) / 2.5) ** 2)
        load = 0.4 + 0.6 * (morning + evening)
        power = max(0.0, self._base * load + self._rng.gauss(0.0, 0.2))
        voltage = 220.0 + self._rng.gauss(0.0, 3.0)
        current = (power * 1000.0) / voltage
        return MeterEvent(
            meter_id=self.meter_id,
            voltage=round(voltage, 2),
            current=round(current, 2),
            power_kw=round(power, 3),
            timestamp=ts.replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        )
