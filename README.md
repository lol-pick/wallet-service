# wallet-service

REST-сервис кошельков на Go + PostgreSQL. Решение тестового задания с упором на корректную работу при высокой конкурентности (1000 RPS на один кошелёк).

## API

```
POST /api/v1/wallet
Content-Type: application/json

{
  "walletId":       "f3e7c25d-6b9a-4b3f-9f6a-87a8c1f9a1c7",
  "operationType":  "DEPOSIT",          // или "WITHDRAW"
  "amount":         1000
}
```

Принимается также `valletId` — оба ключа эквивалентны.

```
GET /api/v1/wallets/{WALLET_UUID}
```

Ответ: `{ "walletId": "...", "balance": 12345 }`.

| Случай | Код |
| --- | --- |
| Успех | 200 |
| Невалидный JSON / amount ≤ 0 / неизвестный operationType / битый UUID | 400 |
| Кошелёк не найден | 404 |
| Недостаточно средств | 422 |
| Реальная авария БД/сети | 500 |


## Архитектура


```
cmd/wallet/main.go        
└── internal/
    ├── domain/           
    ├── usecase/          
    └── adapter/
        ├── httpapi/      
        └── postgres/     
    └── infra/config/     
```

## Конкурентность под 1000 RPS

**Одна атомарная SQL-команда на операцию**:

- **DEPOSIT** — `INSERT ... ON CONFLICT (id) DO UPDATE SET balance = wallets.balance + EXCLUDED.balance RETURNING balance`.
- **WITHDRAW** — CTE, которая в одном round-trip различает три случая (`ok`, `not_found`, `insufficient`):

  ```sql
  WITH existing AS (SELECT balance FROM wallets WHERE id = $1),
       updated  AS (UPDATE wallets SET balance = balance - $2
                    WHERE id = $1 AND balance >= $2 RETURNING balance)
  SELECT
      CASE WHEN NOT EXISTS (SELECT 1 FROM existing) THEN 'not_found'
           WHEN EXISTS     (SELECT 1 FROM updated)  THEN 'ok'
           ELSE 'insufficient' END,
      COALESCE((SELECT balance FROM updated), (SELECT balance FROM existing), 0)
  ```

PostgreSQL берёт строковую блокировку только на время выполнения statement'а и снимает её сразу после autocommit. Никаких deadlock'ов, никаких serialization failures (нет ни repeatable read, ни serializable изоляции — нам достаточно read committed).

CHECK-constraint в БД (`balance >= 0`) — последняя страховка от багов уровня приложения.

Размер пула `pgxpool` — 50 коннектов по умолчанию. При латенси UPDATE ~5 мс этого хватает на 10k RPS с большим запасом.

## Запуск через docker-compose

```bash
make up           # docker compose up --build -d
make logs         # docker compose logs -f app
make down         # docker compose down
```

После старта:
- API: http://localhost:8080
- Postgres: localhost:5433 (внутри сети — `postgres:5432`)
- Health: http://localhost:8080/health



## Тесты

### Юнит-тесты (без БД)

```bash
make test-unit
```

Покрывают:
- `domain` — валидность типа операции;
- `usecase` — все бизнес-правила (deposit, withdraw, ошибки, граничные amount);
- `httpapi` — все коды ответа (200/400/404/422/500), оба ключа JSON, валидация UUID, health;
- `infra/config` — дефолты, переопределение через env, невалидные значения.

### Интеграционные тесты репозитория

Запускают честный Postgres. Если не задана переменная — пропускаются (`t.Skip`).

```bash
docker run --rm -d --name pg-test -p 55432:5432 \
  -e POSTGRES_USER=wallet -e POSTGRES_PASSWORD=wallet -e POSTGRES_DB=wallet \
  postgres:16-alpine

export WALLET_TEST_PG="postgres://wallet:wallet@localhost:55432/wallet?sslmode=disable"
go test ./internal/adapter/postgres/... -race -count=1 -v
```

Главный тест — `TestRepo_Concurrent_NoLostUpdates`: 1000 параллельных операций на один кошелёк, проверяется (а) что не было ни одной 5XX-эквивалентной ошибки, (б) что финальный баланс точно совпадает с расчётным (нет lost updates).

### Все тесты вместе

```bash
WALLET_TEST_PG=... make test
```

## Ручная проверка работоспособности

```bash
# 1. Поднять стек
make up

# 2. Health
curl -s http://localhost:8080/health
# {"status":"ok"}

# 3. Сделать депозит (кошелёк создастся автоматически)
ID=f3e7c25d-6b9a-4b3f-9f6a-87a8c1f9a1c7
curl -s -X POST http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d "{\"walletId\":\"$ID\",\"operationType\":\"DEPOSIT\",\"amount\":1000}"
# {"walletId":"f3e7c25d-...","balance":1000}

# 4. Списание
curl -s -X POST http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d "{\"walletId\":\"$ID\",\"operationType\":\"WITHDRAW\",\"amount\":300}"
# {"walletId":"f3e7c25d-...","balance":700}

# 5. Списание сверх баланса — ожидаем 422
curl -i -s -X POST http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d "{\"walletId\":\"$ID\",\"operationType\":\"WITHDRAW\",\"amount\":9999999}"
# HTTP/1.1 422 Unprocessable Entity

# 6. Баланс
curl -s http://localhost:8080/api/v1/wallets/$ID
# {"walletId":"f3e7c25d-...","balance":700}

# 7. Несуществующий кошелёк — ожидаем 404
curl -i -s http://localhost:8080/api/v1/wallets/00000000-0000-0000-0000-000000000000
```

### Нагрузочный smoke (1000 RPS, одна строка)

Через `hey` или `wrk` бьём `POST /api/v1/wallet` по одному UUID и убеждаемся, что в ответе нет 5XX:

```bash
ID=f3e7c25d-6b9a-4b3f-9f6a-87a8c1f9a1c7
echo "{\"walletId\":\"$ID\",\"operationType\":\"DEPOSIT\",\"amount\":1}" > /tmp/body.json

hey -n 10000 -c 100 -m POST \
    -T 'application/json' \
    -D /tmp/body.json \
    http://localhost:8080/api/v1/wallet
# В выводе hey: Status code distribution — должно быть только [200].
```


