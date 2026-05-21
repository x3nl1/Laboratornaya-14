"""Quick smoke-test всех yaml-файлов в репо.

Используется в CI и при локальной проверке.  Не претендует на проверку
семантики Kubernetes — только синтаксиса YAML.
"""
from __future__ import annotations

import sys
from pathlib import Path

import yaml


def main() -> int:
    repo = Path(__file__).resolve().parent.parent
    targets = list(repo.glob("k8s/*.yaml")) + list(repo.glob("docker/*.yaml")) + list(repo.glob("docker/*.yml"))
    failed = 0
    for path in targets:
        try:
            list(yaml.safe_load_all(path.read_text(encoding="utf-8")))
            print(f"  OK  {path.relative_to(repo)}")
        except yaml.YAMLError as e:
            print(f"  FAIL {path.relative_to(repo)}: {e}")
            failed += 1
    print(f"\nChecked {len(targets)} files, {failed} failed.")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
