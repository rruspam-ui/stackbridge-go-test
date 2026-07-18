# Subscription Aggregation API

REST-сервис для агрегации данных об онлайн-подписках пользователей: CRUDL по записям о подписках и подсчёт суммарной стоимости подписок за период.

## Стек

- Go 1.26, [gin](https://github.com/gin-gonic/gin) — HTTP
- [GORM](https://gorm.io) + `gorm.io/driver/postgres` — доступ к PostgreSQL
- PostgreSQL 16, миграции через [golang-migrate](https://github.com/golang-migrate/migrate) (SQL-файлы в `migrations/`, применяются самим приложением при старте)
- `log/slog` — структурированное логирование
- [cleanenv](https://github.com/ilyakaznacheev/cleanenv) + [godotenv](https://github.com/joho/godotenv) — конфиг из `.yaml`/`.env`
- [swaggo/swag](https://github.com/swaggo/swag) + gin-swagger — Swagger-документация
- Docker / Docker Compose

## Структура проекта

```
cmd/api/            точка входа
internal/
  app/               сборка зависимостей, жизненный цикл HTTP-сервера
  config/            загрузка конфига (yaml + env)
  domain/            доменная модель, ошибки, фильтры
  logger/            конструктор slog.Logger
  migrator/          применение SQL-миграций при старте (golang-migrate как библиотека)
  pkg/monthyear/     конвертация "MM-YYYY" <-> time.Time
  repository/postgres/  GORM-репозиторий
  service/           бизнес-логика (в т.ч. арифметика summary)
  transport/http/    gin-роутер, handler, middleware, dto
migrations/          SQL-миграции (golang-migrate)
configs/config.yaml  дефолтный конфиг (без секретов)
docs/                сгенерированная swagger-документация
```

## Модель подписки

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": "12-2025"
}
```

`price` — целое число рублей. `start_date`/`end_date` — формат `MM-YYYY`, `end_date` опционален. Существование `user_id` не проверяется (управление пользователями вне зоны ответственности сервиса).

## API

| Метод | Путь | Назначение |
|---|---|---|
| POST | `/api/v1/subscriptions` | создать подписку |
| GET | `/api/v1/subscriptions` | список (фильтры `user_id`, `service_name`, пагинация `page`/`page_size`) |
| GET | `/api/v1/subscriptions/{id}` | получить подписку |
| PUT | `/api/v1/subscriptions/{id}` | обновить подписку |
| DELETE | `/api/v1/subscriptions/{id}` | удалить подписку |
| GET | `/api/v1/subscriptions/summary` | суммарная стоимость за период (`from`, `to` — обязательны, `MM-YYYY`; `user_id`, `service_name` — опциональные фильтры) |
| GET | `/healthz` | health-check |
| GET | `/swagger/index.html` | Swagger UI |

Ручка `summary` для каждой подходящей подписки считает число месяцев её активности внутри `[from, to]` и умножает на `price`, результаты суммируются.

## Запуск

Есть два режима — выбираются в зависимости от того, где должен работать сам Go-сервис. В обоих случаях само приложение применяет миграции при старте (`internal/migrator`), отдельный шаг не нужен.

### Локально (сервис на хосте, Postgres в Docker)

```bash
cp .env.example .env        # при необходимости поправить значения
make docker-deps-up         # поднимает только Postgres
make run                    # go run ./cmd/api: применяет миграции и слушает :8080
```

### Полностью в Docker (Postgres + приложение)

```bash
cp .env.example .env
make docker-up              # docker compose --profile full up --build -d
```

Остановить: `make docker-deps-down` (для локального режима) или `make docker-down` (для полного докер-режима).

После запуска в любом режиме:
- API: `http://localhost:8080/api/v1/subscriptions`
- Swagger UI: `http://localhost:8080/swagger/index.html`

## Makefile

`make run` / `make build` / `make tidy` / `make fmt` / `make lint` — сборка/качество кода.
`make swag-gen` — перегенерировать `docs/` после изменения handler/dto-аннотаций.
`make migrate-create name=...` / `make migrate-down` / `make migrate-force version=...` — ручное управление миграциями (создание новых файлов миграций, откат, форс-установка версии); применение при обычном запуске приложение делает само. Выполняются через `migrate/migrate` Docker-образ, установка CLI на хост не требуется.
`make docker-deps-up` / `make docker-deps-down` — только Postgres.
`make docker-up` / `make docker-down` / `make docker-logs` — полный стек в Docker.

## Конфигурация

`configs/config.yaml` — дефолты (не секретные), переопределяются переменными окружения (см. `.env.example`): `HTTP_PORT`, `POSTGRES_HOST/PORT/USER/PASSWORD/DB/SSLMODE`, `LOG_LEVEL`, `LOG_FORMAT`. Путь к yaml-файлу задаётся `CONFIG_PATH` (по умолчанию `configs/config.yaml`).

## Пример запроса

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'

curl "http://localhost:8080/api/v1/subscriptions/summary?from=07-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"
```
