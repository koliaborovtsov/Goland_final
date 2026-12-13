# Учёт личных финансов

Микросервисы: **Auth (HTTP)**, **Ledger (gRPC)**, **Gateway (HTTP)**.
Хранилище: PostgreSQL, кэш: Redis. UI: Google Таблицы + Apps Script.

## Запуск

1. `cp .env.example .env` и замените `JWT_SECRET` случайным значением
2. `make proto`   # генерирует Go-биндинги из proto
3. `make up`      # docker compose up --build -d
4. Проверка: `curl http://localhost:8080/ping` → `{"status":"ok"}`

Ledger проверяет Redis при старте и завершится с ошибкой, если Redis недоступен.
Настройки: `REDIS_ADDR` (по умолчанию `localhost:6379`), `REDIS_DB` (по умолчанию `0`)
и необязательный `REDIS_PASSWORD`. Отчёты кешируются на 30 секунд, списки бюджетов —
на 20 секунд; после изменения бюджета соответствующий кеш инвалидируется.

## Основные эндпоинты

- `POST /api/auth/register` — `{"email":"a@b.c","password":"secret1"}`
- `POST /api/auth/login`    — `{"email":"a@b.c","password":"secret1"}` → `{"token":"..."}`
- `POST /api/budgets`       — `{"category":"food","limit":1000,"period":"2024-06"}`
- `GET  /api/budgets`
- `POST /api/transactions`  — `{"amount":100,"category":"food","description":"lunch","date":"2024-06-10"}`
- `GET  /api/transactions?from=2024-06-01&to=2024-06-30`
- `GET  /api/reports/summary?from=2024-06-01&to=2024-06-30`
- `GET  /api/transactions/export.csv?from=2024-06-01&to=2024-06-30`
- `POST /api/transactions/import` (Content-Type: text/csv, заголовок `amount,category,description,date`)

### cURL-пример

```bash
TOKEN=$(curl -s -X POST localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@x.io","password":"secret1"}' | jq -r .token)

curl -X POST localhost:8080/api/budgets -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"category":"food","limit":500,"period":"2024-06"}'

curl -X POST localhost:8080/api/transactions -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"amount":100,"category":"food","description":"lunch","date":"2024-06-10"}'

# Повторный отчёт — увидим cache_hit=true
curl "localhost:8080/api/reports/summary?from=2024-06-01&to=2024-06-30" \
  -H "Authorization: Bearer $TOKEN"
```


### Как протестировать

### Юнит-тесты

```bash
make test-cover
# или
go test ./... -race -count=1 -coverprofile=cover.out
go tool cover -func=cover.out
```

## Google Таблицы

Скопируйте [Code.js](google-apps-script/Code.js) в Apps Script и выполните
**FinApp → Настроить подключение**. Укажите публичный URL Gateway, email и пароль.
Токен хранится в пользовательских свойствах скрипта, а URL — в свойствах скрипта.