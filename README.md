# go-microservice

Сервис на Go: CRUD по пользователям, метрики Prometheus, rate limiter, аудит в S3.

## Запуск

```bash
docker compose up -d --build
```

Поднимаются два контейнера: сам сервис на порту 8080 и SeaweedFS как S3 на порту 8333.

## API

```bash
# создание
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan Petrov","email":"ivan@example.com"}'

# список
curl http://localhost:8080/api/users

# один пользователь
curl http://localhost:8080/api/users/1

# обновление
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan P.","email":"ivan@example.com"}'

# удаление
curl -X DELETE http://localhost:8080/api/users/1
```

## Метрики

```bash
curl http://localhost:8080/metrics
```

Считается `http_requests_total` с метками `method`, `endpoint`, `status`
и гистограмма `http_request_duration_seconds`.

## Нагрузочные тесты

Прогон на производительность, лимит заведомо выше нагрузки:

```bash
export RATE_LIMIT=1000000
export RATE_BURST=100
docker compose up -d
docker run --rm --network go-microservice_default williamyeh/wrk \
  -t2 -c20 -d30s http://app:8080/api/users
```

Прогон на срабатывание лимитера:

```bash
export RATE_LIMIT=1000
docker compose up -d
docker run --rm --network go-microservice_default williamyeh/wrk \
  -t2 -c20 -d10s http://app:8080/api/users
curl -s http://localhost:8080/metrics | grep 429
```

## Аудит в S3

На POST, PUT и DELETE горутина пишет JSON в бакет `audit-logs`.

```bash
curl -s "http://localhost:8333/audit-logs?list-type=2"
```

## Переменные окружения

| Переменная | По умолчанию | Назначение |
|---|---|---|
| PORT | 8080 | порт сервиса |
| RATE_LIMIT | 1000 | запросов в секунду |
| RATE_BURST | 100 | размер всплеска |
| S3_ENDPOINT | пусто | адрес S3, без него аудит выключен |
| S3_BUCKET | audit-logs | бакет для аудита |
