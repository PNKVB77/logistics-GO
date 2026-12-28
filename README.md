# Логистика ООО «Культура» на Go

Переписывание дипломного проекта (Python, Flask, SQLite) на Go с PostgreSQL (`pgx`), миграциями `goose` и слоистой архитектурой.

## Архитектура

Зависимости направлены только вниз: `handler → service → repo → domain`.

| Слой | Путь | Ответственность |
| --- | --- | --- |
| Точка входа | `cmd/server/main.go` | Сборка зависимостей, запуск HTTP-сервера |
| Домен | `internal/domain` | Модели, константы статусов, ошибки, чистые функции (`LicenceRank`, `IsValidLicence`, `RestCalculation`) |
| Репозиторий | `internal/repo` | SQL, `pgx`, транзакции рейсов, перевод ошибок Postgres в ошибки `domain` |
| Сервис | `internal/service` | Бизнес-правила и оркестрация |
| Транспорт | `internal/handler` | HTTP-обработчики (`net/http` для справочников и заказов, `Gin` для `/trips`) |
| Тесты | `internal/tests` | Unit- и интеграционные тесты |

## Эндпоинты

| Сущность | Роутер | Маршруты |
| --- | --- | --- |
| Health | `net/http` | `GET /health` |
| Водители | `net/http` | `GET/POST /drivers`, `GET/PUT/DELETE /drivers/{id}` |
| Машины | `net/http` | `GET/POST /vehicles`, `GET/PUT/DELETE /vehicles/{id}` |
| Маршруты | `net/http` | `GET/POST /routes`, `GET/PUT/DELETE /routes/{id}` |
| Заказы | `net/http` | `GET/POST /orders`, `GET/PUT/DELETE /orders/{id}` |
| Рейсы | `Gin` | `POST /trips`, `GET /trips?status=`, `GET /trips/:id`, `POST /trips/:id/start`, `POST /trips/:id/complete`, `POST /trips/:id/cancel` |

## Решения и проблемы

- **Где живёт проверка прав и грузоподъёмности на рейсе.** Проверки выполняются внутри транзакции в `internal/repo/trip.go` после `SELECT ... FOR UPDATE` заказа, водителя и машины (порядок блокировок: `orders → drivers → vehicles`). Если вынести их в сервис до транзакции, между чтением и записью сможет вклиниться параллельный запрос (TOCTOU-гонка) и изменить статус или категорию.
- **Почему интерфейсы объявлены у потребителей.** `TripRepo` и остальные интерфейсы репозиториев объявлены в `internal/service`, а интерфейсы сервисов — в `internal/handler`. Это исключает циклические импорты и позволяет подставлять заглушки (fakes) в тестах `internal/tests` без запуска БД.
- **Ошибки Postgres не выходят выше `repo`.** `pgx.ErrNoRows` и `pgconn.PgError` (`23505`, `23503`) переводятся в ошибки `domain` внутри репозиториев.
- **Важно по безопасности.** В старом `reference/python/app.py` содержится зашитый секретный ключ сессии; для публичного репозитория папку `reference/` лучше удалить.\

## Переменные окружения

| Переменная | Обязательна | По умолчанию | Описание |
| --- | --- | --- | --- |
| `ADDR` | Нет | `:8080` | Адрес HTTP-сервера |
| `DATABASE_URL` | Да | — | Строка подключения к PostgreSQL |
| `JWT_SECRET` | Да | — | Секрет для подписи JWT, не короче 32 байт |
| `JWT_TTL` | Нет | `1h` | Срок жизни токена (формат `time.ParseDuration`) |
| `LOG_LEVEL` | Нет | `info` | Уровень логов (`debug`, `info`, `warn`, `error`) |

Пример запуска в PowerShell:

```powershell
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)$env:JWT_SECRET = [Convert]::ToBase64String($bytes)$env:DATABASE_URL = "postgres://USER:PASSWORD@localhost:5432/kultura?sslmode=disable"
go run ./cmd/server