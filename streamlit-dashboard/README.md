# Streamlit-дашборд

Интерактивный веб-дашборд с обновлением в реальном времени.  Читает
JSONL-файл агрегатов от Go-сборщика и каждые `--refresh-s` секунд
перерисовывает KPI, временной ряд, сводную таблицу и почасовой график.

## Запуск

```powershell
# в одном терминале — сборщик
go run ./go-collector/cmd/collector --meters 30 --tick 1s --window 5s `
    --out data/aggregated/window.jsonl

# в другом — дашборд
streamlit run streamlit-dashboard/dashboard.py -- `
    --source data/aggregated/window.jsonl --refresh-s 2
```

Зависимости (помимо общего `python-analyzer`):

```powershell
pip install streamlit streamlit-autorefresh
```

`streamlit-autorefresh` опционален — без него страница обновляется по
ручному F5.

## Структура

* `dashboard.py` — точка входа, разбита на функции `render_*`,
  каждая из которых отвечает за один блок UI.
* `tests/test_dashboard_helpers.py` — unit-тесты pure-функций (без
  запуска самого Streamlit).
