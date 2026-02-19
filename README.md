# go-prometheus-new

Учебный проект с `Go`-сервисом (`app1`), `Prometheus`, `Grafana` и `node-exporter`.

## Что делает проект

- Поднимает стек мониторинга через `docker compose`.
- Запускает `app1` с бизнес-эндпоинтами на `:9092`.
- Отдаёт метрики приложения на `:9091/metrics`.
- `Prometheus` регулярно опрашивает метрики и хранит time-series.
- `Grafana` строит графики по данным из `Prometheus`.

## Состав сервисов

- `app1` (Go-приложение)
- `prometheus` (конфиг: `provisioning/prometheus.yaml`)
- `grafana`
- `node-exporter`

Сервисы доступны на `localhost` через проброшенные порты из `docker-compose.yml`.

## Эндпоинты app1

Бизнес-сервис: `http://localhost:9092`

- `GET /` - список доступных эндпоинтов.
- `GET /health` - проверка состояния сервиса.
- `GET /register?plan=free|pro|enterprise` - имитация регистрации.
- `GET /login?fail=1` - имитация логина (можно форсировать ошибку).
- `GET /purchase?amount=2500` - имитация покупки.
- `GET /work?ms=400` - имитация долгой операции.

Метрики: `http://localhost:9091/metrics`

## Какие метрики считаются

HTTP-метрики:

- `http_requests_total{method,path,status}`
- `http_request_duration_seconds`
- `http_in_flight_requests`

Бизнес-метрики:

- `business_registration`
- `business_registration_total{plan}`
- `business_login_attempts_total{result}`
- `business_orders_total{status}`
- `business_order_amount_rub`
- `dependency_latency_seconds{dependency}`
- `business_background_queue_size`

## Что означают ключевые метрики

- `http_requests_total` - счётчик запросов, база для RPS и error rate.
- `http_request_duration_seconds` - гистограмма latency, база для p95/p99.
- `http_in_flight_requests` - сколько запросов обрабатывается одновременно.
- `business_registration_total{plan}` - регистрации по тарифам.
- `business_login_attempts_total{result}` - успешные/ошибочные логины.
- `business_orders_total{status}` - успешные/ошибочные заказы.
- `business_order_amount_rub` - распределение суммы заказа.
- `dependency_latency_seconds{dependency}` - задержки внешних зависимостей.
- `business_background_queue_size` - размер фоновой очереди.

## Запуск

Из корня проекта:

```bash
docker compose up --build
```

Проверка после старта:

- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000`
- app1: `http://localhost:9092`
- Метрики app1: `http://localhost:9091/metrics`

## Нагрузка на app1 (Windows PowerShell)

```powershell
1..30 | ForEach-Object { curl.exe "http://localhost:9092/register?plan=pro" > $null }
1..30 | ForEach-Object { curl.exe "http://localhost:9092/login" > $null }
1..20 | ForEach-Object { curl.exe "http://localhost:9092/login?fail=1" > $null }
1..30 | ForEach-Object { curl.exe "http://localhost:9092/purchase?amount=$((Get-Random -Minimum 500 -Maximum 7000))" > $null }
1..20 | ForEach-Object { curl.exe "http://localhost:9092/work?ms=$((Get-Random -Minimum 200 -Maximum 1400))" > $null }
```

## Grafana Dashboard (что уже реализовано)

Текущие панели:

- `up` - доступность scrape targets (`prometheus`, `app1`, `node-exporter`).
- `business_registration` - общее число успешных регистраций.
- `memory_consumption` - потребление памяти хоста.

Запросы PromQL:

```promql
up
```

```promql
sum(business_registration_total)
```

```promql
100 * (1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes))
```

## Что демонстрирует проект

- Понимание цепочки `app -> Prometheus -> Grafana`.
- Практика инструментирования Go-сервиса метриками (counter/gauge/histogram).
- Умение писать базовые PromQL-запросы и собирать дашборды.
- Базовый troubleshooting Docker-сети и datasource в Grafana.
