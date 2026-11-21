# ЛР 9. Python + Go + Rust

Выполнил: Борисов Михаил Юрьевич, группа 221331.
Вариант 4: статистика числовой выборки.

## О проекте

Задача — посчитать характеристики выборки чисел (количество, среднее, дисперсию):

- `go/calculator` — фильтр: JSON `{"numbers": [...]}` на stdin, на stdout `count`, `mean`, `variance`,
  `min`, `max`; среднее и дисперсия считаются за один проход (алгоритм Уэлфорда);
- `go/httpserver` — `POST /stats` с тем же входом, отвечает `count`, `mean`, `variance`;
  адрес — флаг `-addr` или переменная `ADDR`, по умолчанию `:8081`;
- `rust/` — модуль `numstat` для Python (PyO3): `sum_squares` и `variance`;
  `python/bench.py` сравнивает его скорость с чистым Python на 2 млн чисел.

`python/call_go.py` — класс `GoStats`: вызывает калькулятор как процесс (`via_process`) или идёт на
HTTP-сервер (`via_http`), ошибки Go превращаются в `GoError`.

## Выполненные задания

| № | Задание | Файлы |
|---|---|---|
| Go-1 | HTTP-сервер с эндпоинтом | `go/httpserver/` |
| Go-4 | Обмен JSON между Python и Go через stdin/stdout | `go/calculator/`, `python/call_go.py` |
| Rust-9 | Сравнение скорости Rust и Python | `rust/src/lib.rs`, `python/bench.py` |

## Что нужно установить

Go 1.22+, Rust stable, Python 3.10+, для модуля Rust — `maturin`.

## Как запустить

```bash
git clone https://github.com/picksaid/LR9_4.git
cd LR9_4

echo '{"numbers": [2, 4, 4, 4, 5, 5, 7, 9]}' | go run ./go/calculator

go run ./go/httpserver
curl -X POST localhost:8081/stats -d '{"numbers": [1, 2, 3, 4]}'
```

Клиент на Python (калькулятор должен быть собран рядом с исходниками):

```bash
go build -C go/calculator -o calculator.exe .     # Linux/macOS: -o calculator
python python/call_go.py 3 1 4 1 5 9
```

Сравнение Rust и Python:

```bash
pip install maturin
cd rust && maturin develop --release && cd ..
python python/bench.py
```

## Проверка

```bash
cd go/calculator && go test ./... && cd ../..
cd go/httpserver && go test ./... && cd ../..
cd rust && cargo test && cd ..
pip install -r requirements-dev.txt
pytest
```

Фикстуры в `python/conftest.py` собирают оба Go-бинарника во временную папку и запускают сервер на
свободном порту; без Go тесты пропускаются. `test_rust.py` пропускается, если `numstat` не установлен.

Итог прогона: Go — 5 тестов, Rust — 3, pytest — 5 passed, 1 skipped.
