# Полная проверка: компиляция и все тесты.
# Запуск:  powershell -ExecutionPolicy Bypass -File scripts/check_all.ps1
$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
Set-Location $repo

Write-Host "=== Go: build + tests (go-collector) ===" -ForegroundColor Cyan
Set-Location "$repo/go-collector"
go build ./...
go test ./...

Write-Host "`n=== Go: build + tests (arrow-server) ===" -ForegroundColor Cyan
Set-Location "$repo/arrow-server"
go build ./...
go test ./...

Write-Host "`n=== Rust: cargo test ===" -ForegroundColor Cyan
Set-Location "$repo/rust-validator"
cargo test

Write-Host "`n=== Python: pytest по всем модулям ===" -ForegroundColor Cyan
$venv = "$repo/rust-validator/.venv/Scripts/python.exe"
if (-not (Test-Path $venv)) {
  Write-Host "venv не найден; используется системный python" -ForegroundColor Yellow
  $venv = "python"
}
$env:PYTHONPATH = "$repo/python-analyzer;$repo/python-collector;$repo/streamlit-dashboard"
& $venv -m pytest "$repo/python-analyzer/tests" "$repo/python-collector/tests" "$repo/streamlit-dashboard/tests" -q

Write-Host "`n=== YAML smoke-test ===" -ForegroundColor Cyan
& $venv "$repo/benchmarks/validate_yaml.py"

Write-Host "`nALL CHECKS PASSED" -ForegroundColor Green
