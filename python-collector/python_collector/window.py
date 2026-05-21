"""Tumbling-window для Python-сборщика."""
from __future__ import annotations

import math
import threading
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone

from .meter import MeterEvent


@dataclass
class Aggregate:
    meter_id: str
    window_start: datetime
    window_end: datetime
    count: int
    avg_power_kw: float
    min_power_kw: float
    max_power_kw: float
    sum_kwh: float
    avg_voltage: float

    def as_dict(self) -> dict[str, object]:
        return {
            "meter_id": self.meter_id,
            "window_start": self.window_start.isoformat().replace("+00:00", "Z"),
            "window_end": self.window_end.isoformat().replace("+00:00", "Z"),
            "count": self.count,
            "avg_power_kw": round(self.avg_power_kw, 3),
            "min_power_kw": round(self.min_power_kw, 3),
            "max_power_kw": round(self.max_power_kw, 3),
            "sum_kwh": round(self.sum_kwh, 3),
            "avg_voltage": round(self.avg_voltage, 2),
        }


class TumblingWindow:
    """Тот же контракт, что и Go-версия: Add → Flush.

    Защита от гонок — обычный threading.Lock; для asyncio достаточно того,
    что Add вызывается из одного цикла событий.
    """

    def __init__(self, start: datetime, duration_s: float) -> None:
        self._lock = threading.Lock()
        self._start = start.astimezone(timezone.utc)
        self._duration = timedelta(seconds=duration_s)
        self._state: dict[str, dict] = {}

    def add(self, e: MeterEvent) -> None:
        with self._lock:
            cur = self._state.get(e.meter_id)
            if cur is None:
                self._state[e.meter_id] = {
                    "count": 1,
                    "sum_p": e.power_kw,
                    "min_p": e.power_kw,
                    "max_p": e.power_kw,
                    "sum_v": e.voltage,
                }
                return
            cur["count"] += 1
            cur["sum_p"] += e.power_kw
            cur["sum_v"] += e.voltage
            if e.power_kw < cur["min_p"]:
                cur["min_p"] = e.power_kw
            if e.power_kw > cur["max_p"]:
                cur["max_p"] = e.power_kw

    def flush(self) -> list[Aggregate]:
        with self._lock:
            end = self._start + self._duration
            hours = self._duration.total_seconds() / 3600.0
            out: list[Aggregate] = []
            for mid, s in sorted(self._state.items()):
                avg_p = s["sum_p"] / s["count"]
                out.append(
                    Aggregate(
                        meter_id=mid,
                        window_start=self._start,
                        window_end=end,
                        count=s["count"],
                        avg_power_kw=avg_p,
                        min_power_kw=s["min_p"],
                        max_power_kw=s["max_p"],
                        sum_kwh=avg_p * hours,
                        avg_voltage=s["sum_v"] / s["count"],
                    )
                )
            self._start = end
            self._state = {}
            return out

    @property
    def start(self) -> datetime:
        with self._lock:
            return self._start

    @staticmethod
    def truncate_to(d: datetime, duration_s: float) -> datetime:
        """Округлить datetime вниз к границе окна (по аналогии с Go's ``Truncate``)."""
        epoch = d.astimezone(timezone.utc).timestamp()
        bucket = math.floor(epoch / duration_s) * duration_s
        return datetime.fromtimestamp(bucket, tz=timezone.utc)
