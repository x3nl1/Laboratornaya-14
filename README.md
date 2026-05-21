# Лабораторная работа №14

**Тема:** Разработка конвейеров обработки данных на Python и Go
**Вариант:** 19 — Анализ энергопотребления (эмуляция счётчиков электроэнергии)
**Уровень:** повышенный (задания 11–30)
**Студент:** Агапов Степан Александрович
**Группа:** 221331

## Цель работы

Освоить построение конвейеров обработки данных (ETL/ELT) с использованием Go для
высокопроизводительного сбора и предобработки и Python для анализа, трансформации
и визуализации с применением современных библиотек (Polars, DuckDB, Apache Arrow).

## Архитектура конвейера

```
                          ┌──────────────┐
                          │     etcd     │  координация шардов
                          └──────┬───────┘
                                 │
                ┌────────────────┼────────────────┐
                ▼                ▼                ▼
        ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
        │ Go-collector │ │ Go-collector │ │ Go-collector │  эмуляция счётчиков,
        │   shard 0    │ │   shard 1    │ │   shard 2    │  tumbling-window
        └──────┬───────┘ └──────┬───────┘ └──────┬───────┘
               │                │                │
               └────────────────┼────────────────┘
                                ▼
                  ┌──────────────────────────────┐
                  │  Rust validator (cgo / PyO3) │
                  └──────────────┬───────────────┘
                                 │
                  ┌──────────────┼─────────────────┐
                  ▼              ▼                 ▼
            ┌───────────┐  ┌──────────┐   ┌──────────────────┐
            │   NATS    │  │  Arrow   │   │   JSON / JSONL   │
            │ (стрим)   │  │  Flight  │   │   (батчи)        │
            └─────┬─────┘  └────┬─────┘   └─────────┬────────┘
                  │             │                   │
                  └─────────────┼───────────────────┘
                                ▼
                  ┌──────────────────────────────┐
                  │  Python: Polars, DuckDB,     │
                  │  Plotly, Streamlit dashboard │
                  └──────────────────────────────┘
```

## Структура репозитория

```
Laboratornaya-14/
├── go-collector/          # распределённый Go-сборщик с tumbling-window
├── arrow-server/          # Go-сервер Arrow Flight RPC
├── rust-validator/        # Rust-библиотека валидации (PyO3)
├── python-analyzer/       # Polars + DuckDB анализатор
├── python-collector/      # asyncio/aiohttp сборщик для бенчмарка
├── streamlit-dashboard/   # дашборд в реальном времени
├── benchmarks/            # сравнение Go vs Python
├── k8s/                   # манифесты для minikube/k3s
├── docker/                # Dockerfile-ы и docker-compose
├── data/                  # промежуточные данные (в .gitignore)
├── docs/                  # графики, скриншоты, отчёты
├── PROMPT_LOG.md          # лог работы с AI-инструментами
└── README.md
```

## Выполненные задания (повышенный уровень)

| № | Задание | Папка |
|---|---------|-------|
| 1 | Распределённый сборщик с координацией через etcd | `go-collector/` |
| 2 | Оконная агрегация (tumbling window) в Go | `go-collector/internal/window/` |
| 3 | Передача данных через Apache Arrow (Flight RPC) | `arrow-server/`, `python-analyzer/arrow_client.py` |
| 4 | Rust-библиотека валидации (PyO3) | `rust-validator/` |
| 5 | Развёртывание в Kubernetes с HPA | `k8s/`, `docker/` |
| 6 | Сравнение производительности Go vs Python | `benchmarks/`, `python-collector/` |
| 7 | Обработка потоковых данных (NATS) | `go-collector/internal/stream/` |
| 8 | Веб-дашборд Streamlit с обновлением в реальном времени | `streamlit-dashboard/` |

## Запуск

### Подготовка окружения

```powershell
# Python зависимости
python -m venv .venv
.venv\Scripts\activate
pip install -r requirements.txt

# Сборка Rust-модуля валидации
cd rust-validator
maturin develop --release
cd ..

# Сборка Go-сборщика
cd go-collector
go build -o ../bin/collector ./cmd/collector
cd ..
```

### Локальный запуск (без Kubernetes)

```powershell
docker compose -f docker/docker-compose.yml up -d   # etcd + NATS

# Запуск 3 шардов сборщика
$env:SHARD_ID="0"; ./bin/collector
# в других терминалах SHARD_ID=1, SHARD_ID=2

# Анализ
python -m python_analyzer.main

# Дашборд
streamlit run streamlit-dashboard/app.py
```

### Запуск тестов

```powershell
go test ./...                # Go-тесты
cargo test                   # Rust-тесты (в rust-validator/)
pytest                       # Python-тесты
```

## Стек технологий

- **Go 1.21+** — стандартная библиотека, `go.etcd.io/etcd/client/v3`,
  `github.com/nats-io/nats.go`, `github.com/apache/arrow/go/v14`
- **Python 3.10+** — `polars`, `duckdb`, `pyarrow`, `plotly`, `streamlit`,
  `aiohttp`, `nats-py`
- **Rust 1.75+** (edition 2021) — `pyo3`, `serde`, `regex`
- **Инфраструктура** — Docker Compose, minikube/k3s, etcd, NATS

## Документы

- [PROMPT_LOG.md](PROMPT_LOG.md) — лог промптов и работа с AI
- [docs/architecture.md](docs/architecture.md) — детальное описание архитектуры
- [docs/performance.md](docs/performance.md) — отчёт о производительности
