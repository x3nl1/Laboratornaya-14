"""Построение визуализаций по агрегатам энергопотребления.

Согласно заданию №9 строится минимум две визуализации.  Здесь — четыре,
поэтому отчёт получается информативнее:

* временной ряд средней мощности по счётчикам;
* гистограмма распределения средней мощности;
* столбчатая диаграмма суммарной энергии за период;
* heat-map "счётчик × час суток".

Графики сохраняются в указанную папку как HTML (Plotly) и PNG (Matplotlib).
"""
from __future__ import annotations

from pathlib import Path

import matplotlib

matplotlib.use("Agg")  # без отображения окна — для серверов и CI
import matplotlib.pyplot as plt  # noqa: E402
import plotly.express as px  # noqa: E402
import polars as pl  # noqa: E402


def plot_power_timeline(df: pl.DataFrame, out_dir: Path) -> Path:
    """Линейный график средней мощности по времени для каждого счётчика."""
    out_dir.mkdir(parents=True, exist_ok=True)
    fig = px.line(
        df.sort("window_start").to_pandas(),
        x="window_start",
        y="avg_power_kw",
        color="meter_id",
        title="Средняя мощность по счётчикам (tumbling-window)",
        labels={"window_start": "Время", "avg_power_kw": "кВт"},
    )
    out = out_dir / "power_timeline.html"
    fig.write_html(out)
    return out


def plot_power_histogram(df: pl.DataFrame, out_dir: Path) -> Path:
    """Гистограмма распределения значений средней мощности."""
    out_dir.mkdir(parents=True, exist_ok=True)
    fig, ax = plt.subplots(figsize=(8, 5))
    ax.hist(df["avg_power_kw"].to_list(), bins=30, color="#3a86ff", edgecolor="white")
    ax.set_title("Распределение avg_power_kw по окнам")
    ax.set_xlabel("кВт")
    ax.set_ylabel("число окон")
    out = out_dir / "power_histogram.png"
    fig.tight_layout()
    fig.savefig(out, dpi=120)
    plt.close(fig)
    return out


def plot_total_kwh(summary: pl.DataFrame, out_dir: Path) -> Path:
    """Столбчатая диаграмма суммарной энергии (top-15)."""
    out_dir.mkdir(parents=True, exist_ok=True)
    top = summary.head(15).to_pandas()
    fig = px.bar(
        top,
        x="meter_id",
        y="total_kwh",
        title="Суммарное потребление за период (топ-15 счётчиков)",
        labels={"meter_id": "Счётчик", "total_kwh": "Σ кВт·ч"},
    )
    out = out_dir / "total_kwh.html"
    fig.write_html(out)
    return out


def plot_hourly_heatmap(df: pl.DataFrame, out_dir: Path) -> Path:
    """Heatmap counter × hour, цвет — средняя мощность."""
    out_dir.mkdir(parents=True, exist_ok=True)
    pivot = (
        df.with_columns(pl.col("window_start").dt.hour().alias("hour"))
        .group_by(["meter_id", "hour"])
        .agg(pl.col("avg_power_kw").mean().alias("avg_power"))
        .sort(["meter_id", "hour"])
        .to_pandas()
        .pivot(index="meter_id", columns="hour", values="avg_power")
    )
    fig, ax = plt.subplots(figsize=(12, max(4, 0.3 * len(pivot))))
    im = ax.imshow(pivot.values, aspect="auto", cmap="viridis")
    ax.set_xticks(range(len(pivot.columns)))
    ax.set_xticklabels(pivot.columns)
    ax.set_yticks(range(len(pivot.index)))
    ax.set_yticklabels(pivot.index)
    ax.set_title("Средняя мощность: счётчик × час суток")
    fig.colorbar(im, ax=ax, label="кВт")
    out = out_dir / "hourly_heatmap.png"
    fig.tight_layout()
    fig.savefig(out, dpi=120)
    plt.close(fig)
    return out
