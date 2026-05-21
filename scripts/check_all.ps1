# Полная проверка: компиляция и все тесты на трёх языках.
# Запуск:  powershell -ExecutionPolicy Bypass -File scripts/check_all.ps1
$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot

Write-Host "=== Go: build + tests (go-collector) ===" -ForegroundColor Cyan
Push-Location "$repo/go-collector"
go build ./...
go test ./...
Pop-Location

Write-Host "`n=== Go: build + tests (arrow-server) ===" -ForegroundColor Cyan
Push-Location "$repo/arrow-server"
go build ./...
go test ./...
Pop-Location

Write-Host "`n=== Rust: cargo test ===" -ForegroundColor Cyan
Push-Location "$repo/rust-validator"
cargo test
Pop-Location

# Pytest каждый проект отдельно: pytest падает, если запускать сразу несколько
# проектов с независимыми conftest и одинаковыми именами тестовых файлов.
$venv = "$repo/rust-validator/.venv/Scripts/python.exe"
if (-not (Test-Path $venv)) {
  Write-Host "venv не найден; используется системный python" -ForegroundColor Yellow
  $venv = "python"
}

foreach ($pkg in @("python-analyzer", "python-collector", "streamlit-dashboard")) {
  Write-Host "`n=== Python: pytest ($pkg) ===" -ForegroundColor Cyan
  $env:PYTHONPATH = "$repo/$pkg"
  & $venv -m pytest "$repo/$pkg/tests" -q
}

Write-Host "`n=== YAML smoke-test ===" -ForegroundColor Cyan
& $venv "$repo/benchmarks/validate_yaml.py"

Write-Host "`nALL CHECKS PASSED" -ForegroundColor Green
