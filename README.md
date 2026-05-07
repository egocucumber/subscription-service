# Subscription Service

REST-сервис для агрегации данных об онлайн-подписках пользователей.

## Стек

- **Go** — стандартная библиотека `log/slog` для логирования
- **PostgreSQL 16** — хранилище данных
- **chi** — HTTP-роутер
- **pgx v5** — драйвер PostgreSQL с пулом соединений
- **golang-migrate** — миграции БД (embedded в бинарь)
- **go-playground/validator** — валидация входных данных
- **swaggo/swag** — Swagger-документация
- **viper + godotenv** — конфигурация через `.env` / переменные окружения

## Запуск

```bash
docker compose up --build
```

Сервис поднимается на `http://localhost:8080`.  
Swagger UI доступен по адресу `http://localhost:8080/swagger/index.html`.

## Конфигурация

Скопируй `.env.example` в `.env` и при необходимости измени значения:

```bash
cp .env.example .env
```

| Переменная   | По умолчанию  | Описание                                    |
| ------------ | ------------- | ------------------------------------------- |
| SERVER_PORT  | 8080          | Порт HTTP-сервера                           |
| DB_HOST      | postgres      | Хост PostgreSQL                             |
| DB_PORT      | 5432          | Порт PostgreSQL                             |
| DB_NAME      | subscriptions | Имя базы данных                             |
| DB_USER      | postgres      | Пользователь БД                             |
| DB_PASSWORD  | postgres      | Пароль БД                                   |
| DB_SSLMODE   | disable       | SSL-режим подключения                       |
| DB_MAX_CONNS | 25            | Максимум соединений в пуле                  |
| LOG_LEVEL    | info          | Уровень логирования (debug/info/warn/error) |

## API

Базовый путь: `/api/v1/subscriptions`

| Метод  | Путь     | Описание                        |
| ------ | -------- | ------------------------------- |
| POST   | `/`      | Создать подписку                |
| GET    | `/`      | Список подписок (с фильтрацией) |
| GET    | `/{id}`  | Получить подписку по ID         |
| PUT    | `/{id}`  | Обновить подписку               |
| DELETE | `/{id}`  | Удалить подписку                |
| GET    | `/total` | Суммарная стоимость за период   |

### Создание подписки

```http
POST /api/v1/subscriptions
Content-Type: application/json

{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": "12-2025"
}
```

Поле `end_date` — опционально. Формат дат: `MM-YYYY`.

### Список подписок

```
GET /api/v1/subscriptions?user_id=<uuid>&service_name=<str>&page=1&per_page=20
```

### Суммарная стоимость

```
GET /api/v1/subscriptions/total?from=07-2025&to=12-2025&user_id=<uuid>&service_name=<str>
```

Параметры `from` и `to` обязательны. `user_id` и `service_name` — опциональные фильтры.

Стоимость считается как `price × количество_месяцев_пересечения` для каждой подходящей подписки.

**Пример ответа:**

```json
{
  "total": 2400,
  "currency": "RUB",
  "period_from": "07-2025",
  "period_to": "12-2025"
}
```

## Локальная разработка

**Зависимости:**

```bash
make init
```

**Генерация Swagger-документации:**

```bash
make swagger
```

**Сборка бинаря:**

```bash
make build
```

**Запуск локально** (нужен запущенный PostgreSQL):

```bash
make run
```

**Запуск через Docker Compose:**

```bash
make docker-up
```

## Структура проекта

```
.
├── cmd/api/            # Точка входа, конфигурация сервера
├── internal/
│   ├── config/         # Загрузка конфигурации
│   ├── domain/         # Модели, DTO, ошибки
│   ├── handler/        # HTTP-хендлеры, middleware
│   ├── repository/     # Интерфейс и PostgreSQL-реализация
│   └── service/        # Бизнес-логика
├── docs/               # Сгенерированная Swagger-документация
├── Dockerfile
├── docker-compose.yml
└── .env.example
```

Миграции встроены в бинарь через `//go:embed` и применяются автоматически при старте.
