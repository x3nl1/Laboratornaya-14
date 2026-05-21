"""Python-анализатор для агрегатов энергопотребления.

Состоит из четырёх компонентов:

* :mod:`python_analyzer.io_jsonl`  — чтение JSONL-вывода Go-сборщика;
* :mod:`python_analyzer.transform` — очистка и валидация Polars-датафрейма;
* :mod:`python_analyzer.analytics` — агрегации и SQL-анализ через DuckDB;
* :mod:`python_analyzer.viz`       — построение графиков (Plotly + Matplotlib).

Точка входа :mod:`python_analyzer.main` объединяет всё в один pipeline.
"""

__version__ = "0.1.0"
