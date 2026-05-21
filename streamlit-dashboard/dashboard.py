"""Веб-дашборд Streamlit с обновлением в реальном времени.

Это задание №8 (повышенный уровень).  Источник данных — JSONL-файл с
агрегатами от Go-сборщика; дашборд читает его раз в N секунд и показывает:

* KPI: суммарную мощность, число активных счётчиков, пик за последний час;
* линейный график avg_power_kw по счётчикам;
* тепловую карту нагрузки (счётчик × час суток);
* таблицу с последними значениями.

Запуск::

    streamlit run streamlit-dashboard/dashboard.py -- --source data/aggregated/window.jsonl
"""
from __future__ import annotations

import argparse
import sys
from pathlib import Path

import plotly.express as px
import polars as pl
import streamlit as st

# Streamlit запускает скрипт как top-level — добавим путь к python_analyzer.
REPO = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(REPO / "python-analyzer"))

from python_analyzer.analytics import aggregate_by_meter, hourly_load  # noqa: E402
from python_analyzer.io_jsonl import read_jsonl  # noqa: E402


def parse_args() -> argparse.Namespace:
    """Streamlit передаёт CLI-флаги после ``--``; берём своё значение source."""
    parser = argparse.ArgumentParser(add_help=False)
    parser.add_argument(
        "--source",
        default=str(REPO / "data" / "aggregated" / "window.jsonl"),
        help="JSONL-файл с агрегатами от сборщика",
    )
    parser.add_argument("--refresh-s", type=int, default=2)
    args, _ = parser.parse_known_args()
    return args


def render_kpis(df: pl.DataFrame) -> None:
    cols = st.columns(4)
    if df.height == 0:
        for c in cols:
            c.metric("—", "0")
        return
    total_power = df["avg_power_kw"].sum()
    active_meters = df["meter_id"].n_unique()
    peak_hour = df["max_power_kw"].max()
    last_window = df["window_end"].max()

    cols[0].metric("Σ avg_power, кВт", f"{total_power:.1f}")
    cols[1].metric("Активных счётчиков", str(active_meters))
    cols[2].metric("Пик за период, кВт", f"{peak_hour:.2f}")
    cols[3].metric("Последнее окно", str(last_window))


def render_timeline(df: pl.DataFrame) -> None:
    st.subheader("Средняя мощность по счётчикам")
    if df.height == 0:
        st.info("Нет данных. Запустите Go-сборщик.")
        return
    fig = px.line(
        df.sort("window_start").to_pandas(),
        x="window_start",
        y="avg_power_kw",
        color="meter_id",
        labels={"window_start": "Время", "avg_power_kw": "кВт"},
    )
    st.plotly_chart(fig, use_container_width=True)


def render_summary_table(df: pl.DataFrame) -> None:
    st.subheader("Сводка по счётчикам")
    summary = aggregate_by_meter(df).head(20)
    st.dataframe(summary.to_pandas(), use_container_width=True)


def render_hourly(df: pl.DataFrame) -> None:
    st.subheader("Средняя мощность по часам")
    if df.height == 0:
        return
    hl = hourly_load(df).to_pandas()
    fig = px.bar(hl, x="hour", y="avg_power", labels={"hour": "Час", "avg_power": "кВт"})
    st.plotly_chart(fig, use_container_width=True)


def main() -> None:
    args = parse_args()
    st.set_page_config(page_title="Energy meters dashboard", layout="wide")
    st.title("Дашборд энергопотребления (вариант 19)")

    src = Path(args.source)
    st.caption(f"Источник: `{src}` — обновление раз в {args.refresh_s} с")

    # Авто-рефреш страницы каждые N секунд.
    # st.experimental_rerun() работает только из callback'ов, поэтому
    # используем мета-тег.  Если streamlit-autorefresh не установлен,
    # пользователь жмёт R вручную.
    try:
        from streamlit_autorefresh import st_autorefresh  # type: ignore

        st_autorefresh(interval=args.refresh_s * 1000, key="dashboard_refresh")
    except ImportError:
        st.caption("ℹ установите streamlit-autorefresh для авто-обновления.")

    df = read_jsonl(src)
    render_kpis(df)
    render_timeline(df)
    cols = st.columns([2, 1])
    with cols[0]:
        render_summary_table(df)
    with cols[1]:
        render_hourly(df)


if __name__ == "__main__":
    main()
