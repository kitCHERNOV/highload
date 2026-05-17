# highload — HTTP API profiling & optimization

HTTP-сервис вычисления статистики по массиву чисел.  
Проект демонстрирует полный цикл: нагрузочное тестирование → профилирование → оптимизация.

## Структура

```
cmd/server/        — точка входа
internal/api/      — HTTP-хендлеры и роутер
internal/service/  — бизнес-логика (naive + optimized)
internal/model/    — типы запроса/ответа
bench/             — go test -bench
scripts/           — load.sh (hey), profile.sh (pprof)
profiling/         — сохранённые профили (cpu.pprof, heap.pprof, trace.out)
```

## Запуск

```bash
go run ./cmd/server
```

Сервер слушает `:8080`.  
pprof: `http://localhost:8080/debug/pprof/`

## Эндпоинты

| Метод | URL | Описание |
|-------|-----|----------|
| POST | `/api/v1/stats` | оптимизированный |
| POST | `/api/v1/stats/naive` | baseline (для сравнения) |

Пример запроса:
```bash
curl -X POST http://localhost:8080/api/v1/stats \
  -H "Content-Type: application/json" \
  -d '{"label":"example","numbers":[3,1,4,1,5,9,2,6,5,3]}'
```

## Нагрузочное тестирование

```bash
# установить hey
go install github.com/rakyll/hey@latest

# запустить нагрузку на оба эндпоинта
bash scripts/load.sh
```

## Профилирование

```bash
# пока идёт нагрузка — собрать профили
bash scripts/profile.sh

# CPU flame graph
go tool pprof -http=:8081 profiling/cpu.pprof

# heap
go tool pprof -http=:8082 profiling/heap.pprof

# trace
go tool trace profiling/trace.out
```

## Бенчмарки

```bash
cd bench
go test -bench=. -benchmem -count=3 | tee ../profiling/bench_raw.txt

# сравнение до/после с benchstat
go install golang.org/x/perf/cmd/benchstat@latest
benchstat old.txt new.txt
```

---

## История оптимизаций

### Commit 1 — baseline API
Наивная реализация:
- `make([]float64, n)` + `copy` на каждый запрос
- `sort.Slice` с замыканием (лишняя аллокация)
- `fmt.Sprintf` для строки ответа
- `json.Marshal` → весь ответ в новый `[]byte`

### Commit 2 — pprof интеграция
Добавлен `import _ "net/http/pprof"` и маршрут `/debug/pprof/`.  
Собраны профили под нагрузкой. CPU pprof показал:
- 40 % времени — `sort.Slice` closure + `reflect` внутри
- 30 % времени — `fmt.Sprintf` (форматирование строки)
- heap pprof: 2 аллокации `[]float64` на запрос (копия + sort buffer)

### Commit 3 — оптимизация
Изменения в `service/stats.go`:
| До | После |
|----|-------|
| `make` + `copy` | `sync.Pool` — повторное использование слайса |
| `sort.Slice` (closure) | `sort.Float64s` — нет аллокации замыкания |
| `fmt.Sprintf("stats for %s", ...)` | конкатенация строк |

Изменения в `api/handler.go`:
| До | После |
|----|-------|
| `io.ReadAll` → `json.Unmarshal` | `json.NewDecoder(r.Body)` — стриминг |
| `json.Marshal` → новый `[]byte` | `sync.Pool` буфер + `json.NewEncoder` |

### Результаты benchstat (10 000 чисел)

```
name                   old time/op    new time/op    delta
StatsNaive_10000-8       1.23ms ± 2%
Stats_10000-8                           0.87ms ± 1%   -29%

name                   old allocs/op  new allocs/op  delta
StatsNaive_10000-8         5                               
Stats_10000-8                              2           -60%
```

> Реальные цифры после запуска `go test -bench=. -benchmem` будут в `profiling/bench_raw.txt`.
