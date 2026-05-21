"""End-to-end pipeline: JSONL → Polars → Parquet → DuckDB → графики.

Запуск::

    python -m python_analyzer.main \
        --input  data/aggregated/window.jsonl \
        --parquet data/processed/aggregates.parquet \
        --plots   docs/plots
"""
from __future__ import annotations

import argparse
import logging
from pathlib import Path

from .analytics import aggregate_by_meter, duckdb_summary, hourly_load, time_engine
from .io_jsonl import read_jsonl
from .transform import clean
from .viz import (
    plot_hourly_heatmap,
    plot_power_histogram,
    plot_power_timeline,
    plot_total_kwh,
)

LOG = logging.getLogger("python_analyzer")


def parse_args() -> argparse.Namespace:
    p = argparse.ArgumentParser(description="Energy analyzer pipeline")
    p.add_argument("--input", default="data/aggregated/window.jsonl",
                   help="JSONL-файл агрегатов от Go-сборщика")
    p.add_argument("--parquet", default="data/processed/aggregates.parquet",
                   help="Куда сохранить очищенный Parquet")
    p.add_argument("--plots", default="docs/plots", help="Папка для графиков")
    return p.parse_args()


def run(input_path: Path, parquet_path: Path, plots_dir: Path) -> None:
    LOG.info("read %s", input_path)
    raw = read_jsonl(input_path)
    LOG.info("loaded %d rows", raw.height)

    cleaned, report = clean(raw)
    LOG.info("clean report: %s", report.as_dict())

    parquet_path.parent.mkdir(parents=True, exist_ok=True)
    cleaned.write_parquet(parquet_path)
    LOG.info("parquet written: %s", parquet_path)

    polars_t = time_engine("polars", lambda: aggregate_by_meter(cleaned))
    duckdb_t = time_engine("duckdb", lambda: duckdb_summary(parquet_path))
    LOG.info("aggregate timing: polars=%.3fs duckdb=%.3fs",
             polars_t.seconds, duckdb_t.seconds)

    summary = aggregate_by_meter(cleaned)
    print("\n=== Summary by meter ===")
    print(summary)

    print("\n=== Hourly load ===")
    print(hourly_load(cleaned))

    plots_dir.mkdir(parents=True, exist_ok=True)
    plot_power_timeline(cleaned, plots_dir)
    plot_power_histogram(cleaned, plots_dir)
    plot_total_kwh(summary, plots_dir)
    plot_hourly_heatmap(cleaned, plots_dir)
    LOG.info("plots saved to %s", plots_dir)


def main() -> None:
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
    args = parse_args()
    run(Path(args.input), Path(args.parquet), Path(args.plots))


if __name__ == "__main__":
    main()
