# var / Локальные данные pacsctl

**EN:** Runtime JSON written by CLI commands. This folder is gitignored except this README. Default scan output: `scan.json`. Copy shape from [`examples/scan.v1.json`](../examples/scan.v1.json) if you edit files by hand.

**RU:** Рабочие JSON-файлы утилиты. Каталог в git не коммитится (кроме этого README). По умолчанию результат `scan` → `scan.json`. Образец структуры — `examples/scan.v1.json`.

| File | Command | Schema |
|------|---------|--------|
| `scan.json` | `pacsctl scan` | `pacsctl.scan.v1` |

Future: `dicom.json`, `inventory.json` — same directory by default.