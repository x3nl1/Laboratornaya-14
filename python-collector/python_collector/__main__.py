"""CLI-обёртка над python_collector.collector."""
from __future__ import annotations

import argparse
import asyncio
import logging
import signal
from pathlib import Path

from .collector import Collector, Config


def parse_args() -> argparse.Namespace:
    p = argparse.ArgumentParser(description="Python energy meter collector")
    p.add_argument("--meters", type=int, default=30)
    p.add_argument("--tick", type=float, default=1.0, help="секунд между опросами")
    p.add_argument("--window", type=float, default=10.0, help="длительность окна, с")
    p.add_argument("--out", default="data/aggregated/python_window.jsonl")
    p.add_argument("--run-for", type=float, default=0.0, dest="run_for",
                   help="если > 0, остановиться через этот интервал")
    return p.parse_args()


async def _run(cfg: Config) -> None:
    coll = Collector(cfg)
    loop = asyncio.get_running_loop()
    for s in (signal.SIGINT, signal.SIGTERM):
        try:
            loop.add_signal_handler(s, coll.stop)
        except NotImplementedError:
            # Windows не поддерживает loop.add_signal_handler — игнорируем.
            break
    await coll.run()


def main() -> None:
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    args = parse_args()
    cfg = Config(
        meters=args.meters,
        tick_s=args.tick,
        window_s=args.window,
        out_path=Path(args.out),
        run_for_s=args.run_for,
    )
    asyncio.run(_run(cfg))


if __name__ == "__main__":
    main()
