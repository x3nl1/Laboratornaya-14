"""Сравнительный бенчмарк Go-сборщика и Python-сборщика.

Запускает обе версии под одинаковой нагрузкой (один и тот же набор счётчиков
и общая длительность) и измеряет:

* реальное время работы;
* пиковое потребление RSS-памяти;
* среднюю загрузку CPU;
* объём JSONL-файла на выходе и количество записанных строк.

Результат сохраняется в ``docs/perf/benchmark.json`` и в виде Plotly-графиков
в ``docs/perf/*.html`` (задание №6 повышенного уровня).
"""
from __future__ import annotations

import argparse
import json
import os
import platform
import shutil
import subprocess
import sys
import time
from dataclasses import asdict, dataclass
from pathlib import Path
from typing import Sequence

import plotly.graph_objects as go
import psutil
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402


@dataclass
class BenchResult:
    name: str
    elapsed_s: float
    peak_rss_mb: float
    avg_cpu_pct: float
    jsonl_bytes: int
    jsonl_rows: int


def _measure(proc: subprocess.Popen, sample_every: float = 0.1) -> tuple[float, float]:
    """Снимает пиковое RSS и среднее CPU% во время выполнения процесса."""
    p = psutil.Process(proc.pid)
    peak_rss = 0.0
    cpu_samples: list[float] = []
    p.cpu_percent(None)  # инициализация
    while proc.poll() is None:
        try:
            rss = p.memory_info().rss
            peak_rss = max(peak_rss, rss)
            cpu_samples.append(p.cpu_percent(None))
        except psutil.NoSuchProcess:
            break
        time.sleep(sample_every)
    avg_cpu = sum(cpu_samples) / len(cpu_samples) if cpu_samples else 0.0
    return peak_rss / (1024 * 1024), avg_cpu


def _count_jsonl(path: Path) -> tuple[int, int]:
    if not path.exists():
        return 0, 0
    lines = 0
    with path.open("r", encoding="utf-8") as f:
        for _ in f:
            lines += 1
    return path.stat().st_size, lines


def _run_one(name: str, cmd: Sequence[str], out_path: Path, env: dict | None = None) -> BenchResult:
    if out_path.exists():
        out_path.unlink()
    out_path.parent.mkdir(parents=True, exist_ok=True)
    print(f">>> {name}: {' '.join(cmd)}")
    t0 = time.perf_counter()
    proc = subprocess.Popen(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    peak_rss_mb, avg_cpu = _measure(proc)
    rc = proc.wait()
    elapsed = time.perf_counter() - t0
    if rc != 0:
        out, _ = proc.communicate()
        raise RuntimeError(f"{name} exited with code {rc}: {out!r}")
    size, rows = _count_jsonl(out_path)
    return BenchResult(
        name=name,
        elapsed_s=round(elapsed, 3),
        peak_rss_mb=round(peak_rss_mb, 2),
        avg_cpu_pct=round(avg_cpu, 2),
        jsonl_bytes=size,
        jsonl_rows=rows,
    )


def build_go_binary(repo: Path) -> Path:
    """Собирает Go-сборщик в repo/benchmarks/_bin/collector(.exe)."""
    bin_dir = repo / "benchmarks" / "_bin"
    bin_dir.mkdir(parents=True, exist_ok=True)
    binary = bin_dir / ("collector.exe" if platform.system() == "Windows" else "collector")
    cmd = ["go", "build", "-o", str(binary), "./cmd/collector"]
    print(">>> go build", " ".join(cmd))
    subprocess.check_call(cmd, cwd=repo / "go-collector")
    return binary


def make_charts(results: list[BenchResult], out_dir: Path) -> None:
    """Сохраняет графики сравнения как PNG (компактно для git).

    Plotly HTML включает огромный inline JS (~5 МБ на файл), поэтому
    в git коммитим только PNG-версии (десятки КБ), а HTML генерится локально.
    """
    out_dir.mkdir(parents=True, exist_ok=True)
    metrics = [
        ("elapsed_s", "Время выполнения, c"),
        ("peak_rss_mb", "Пиковое RSS, МБ"),
        ("avg_cpu_pct", "Средний CPU, %"),
        ("jsonl_rows", "Записанных строк"),
        ("jsonl_bytes", "Размер JSONL, байт"),
    ]
    names = [r.name for r in results]
    for key, title in metrics:
        values = [getattr(r, key) for r in results]
        fig, ax = plt.subplots(figsize=(6, 4))
        bars = ax.bar(names, values, color=["#4c72b0", "#dd8452"])
        ax.set_title(title)
        ax.set_ylabel(title)
        for bar, v in zip(bars, values):
            ax.text(bar.get_x() + bar.get_width() / 2, bar.get_height(), f"{v}",
                    ha="center", va="bottom", fontsize=10)
        fig.tight_layout()
        fig.savefig(out_dir / f"{key}.png", dpi=110)
        plt.close(fig)
        # Plotly-версия — для интерактива, в git не коммитим (размер).
        plotly_fig = go.Figure(data=[go.Bar(x=names, y=values, text=values, textposition="outside")])
        plotly_fig.update_layout(title=title, yaxis_title=title)
        plotly_fig.write_html(out_dir / f"{key}.html", include_plotlyjs="cdn")


def main() -> None:
    repo = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(description="Compare Go and Python collectors")
    parser.add_argument("--meters", type=int, default=50)
    parser.add_argument("--tick", type=float, default=0.1)
    parser.add_argument("--window", type=float, default=1.0)
    parser.add_argument("--run-for", type=float, default=10.0, dest="run_for")
    parser.add_argument("--out-dir", default=str(repo / "docs" / "perf"))
    args = parser.parse_args()

    binary = build_go_binary(repo)

    go_jsonl = repo / "data" / "bench" / "go.jsonl"
    py_jsonl = repo / "data" / "bench" / "py.jsonl"

    go_cmd = [
        str(binary),
        f"--meters={args.meters}",
        f"--tick={args.tick}s",
        f"--window={args.window}s",
        "--flush=200ms",
        "--batch=10",
        f"--run-for={args.run_for}s",
        f"--out={go_jsonl}",
    ]
    py_cmd = [
        sys.executable, "-m", "python_collector",
        f"--meters={args.meters}",
        f"--tick={args.tick}",
        f"--window={args.window}",
        f"--run-for={args.run_for}",
        f"--out={py_jsonl}",
    ]
    py_env = os.environ.copy()
    py_env["PYTHONPATH"] = str(repo / "python-collector")

    results = [
        _run_one("go", go_cmd, go_jsonl),
        _run_one("python", py_cmd, py_jsonl, env=py_env),
    ]

    out_dir = Path(args.out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    (out_dir / "benchmark.json").write_text(
        json.dumps([asdict(r) for r in results], indent=2, ensure_ascii=False),
        encoding="utf-8",
    )
    make_charts(results, out_dir)
    print("\n=== Results ===")
    for r in results:
        print(r)
    print(f"\nReports: {out_dir}")

    # уберём за собой data/bench/
    bench_dir = repo / "data" / "bench"
    if bench_dir.exists():
        shutil.rmtree(bench_dir, ignore_errors=True)


if __name__ == "__main__":
    main()
