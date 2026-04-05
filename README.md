# 🏢 Meeting Room Booking API

[![Go Version](https://img.shields.io/badge/Go-1.25.5-blue.svg)](https://golang.org/)

> REST API для бронирования переговорных комнат с ролями, расписаниями, автогенерацией слотов и JWT-аутентификацией.

## 📖 Описание

`Meeting Room Booking API` — backend-сервис на Go для:
- управления переговорками
- создания расписаний доступности
- поиска свободных слотов
- бронирования и отмены бронирований

Архитектура: `handler -> service -> repository`.

## ✨ Возможности

- Аутентификация:
  - `POST /dummyLogin` (обязательный endpoint по ТЗ)
  - `POST /register`
  - `POST /login`
- Переговорки:
  - `POST /rooms/create` (только `admin`)
  - `GET /rooms/list` (`admin`, `user`)
- Расписания:
  - `POST /rooms/{roomId}/schedule/create` (только `admin`, только один раз)
- Слоты:
  - `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`
- Брони:
  - `POST /bookings/create` (только `user`)
  - `GET /bookings/my` (только `user`)
  - `POST /bookings/{bookingId}/cancel` (только `user`)
  - `GET /bookings/list` (только `admin`)
- Системный endpoint:
  - `GET /_info` -> всегда `200 OK`

## 🧠 Подход к созданию слотов

Выбран подход **on-demand генерации слотов** (ленивая генерация при запросе).

Как работает:
1. Клиент вызывает `GET /rooms/{roomId}/slots/list?date=...`.
2. Сервис проверяет, есть ли слоты на эту дату.
3. Если слотов нет, берётся расписание комнаты (`daysOfWeek`, `startTime`, `endTime`).
4. Генерируются 30-минутные интервалы.
5. Слоты сохраняются в БД через `ON CONFLICT DO NOTHING` (идемпотентно).
6. В ответе возвращаются только свободные слоты (исключая `bookings.status='active'`).

Почему так:
- не нужен отдельный фоновый планировщик
- генерация выполняется только для реально запрошенных дат
- проще сопровождать в рамках тестового задания

## 📹 Опциональная ссылка на конференцию при бронировании

В `POST /bookings/create` поддержан флаг:

```json
{
  "slotId": "uuid",
  "createConferenceLink": true
}
```

Если `createConferenceLink=true`, сервис:
1. вызывает внешний `Conference Service` (в проекте реализован mock),
2. получает ссылку,
3. сохраняет её в `booking.conferenceLink`.

### Смоделированные сбои и решения

Смоделированы сценарии:
- недоступность сервиса (`unavailable`/`timeout`)
- некорректный ответ (`bad_response`)
- внутренняя ошибка после успешного получения ссылки (`fail-after-link`)

Принятое поведение:
- если ссылка не получена, бронь **не создаётся**
- если ошибка возникла после получения ссылки, но до записи в БД, бронь **не создаётся**
- компенсация удаления внешней ссылки в mock-режиме **не выполняется**

Заголовки для тестирования:
- `X-Conference-Mock-Mode: unavailable | timeout | bad_response`
- `X-Conference-Fail-After-Link: true`

## 🚀 Установка и запуск

### Предварительные требования

- Go `1.25.5+`
- Docker / Docker Compose

### Конфигурация

Шаблон конфига:

- `config/config.example.yaml`

Для локального запуска можно использовать:
- `config/config.yaml` (локальный режим)
- `config/config.docker.yaml` (для контейнера `app`, задаётся через `CONFIG_PATH`)

Пример `config/config.yaml`:

```yaml
env: "local"

http_server:
  address: "localhost:8080"
  timeout: 4s
  idle_timeout: 60s

postgres:
  postgres_user: root
  postgres_password: 1234
  postgres_port: 5432
  postgres_db: room_meetings_db
  postgres_host: localhost

jwt:
  secret: "74fcdbf30a1f3b32512ee257fc907677af3aa73b719adb66814106ac83641c81"
  ttl: 24h
```

Пример `config/config.docker.yaml`:

```yaml
env: "local"

http_server:
  address: "0.0.0.0:8080"
  timeout: 4s
  idle_timeout: 60s

postgres:
  postgres_user: root
  postgres_password: 1234
  postgres_port: 5432
  postgres_db: room_meetings_db
  postgres_host: db

jwt:
  secret: "74fcdbf30a1f3b32512ee257fc907677af3aa73b719adb66814106ac83641c81"
  ttl: 24h
```

### Запуск

```bash
make up
```

### Наполнение БД тестовыми данными

```bash
make seed
```

### Остановка

```bash
make down
```

## 🔐 Авторизация

Для защищённых endpoint’ов:

```http
Authorization: Bearer <token>
```

## 📄 Swagger

В коде настроены аннотации `swaggo`.

Генерация Swagger:

```bash
make swagger
```

## 🧪 Тестирование

```bash
make test
```

Покрытие:

```bash
GOCACHE=/tmp/go-build-cache go test ./... -coverprofile=coverage.out
GOCACHE=/tmp/go-build-cache go tool cover -func=coverage.out
```

## ⚡ Нагрузочное тестирование (k6)

Сценарий: `loadtest/k6.js`

Профиль:
- `100 RPS`
- `60s`
- `constant-arrival-rate`
- микс:
  - `80%` -> `GET /rooms/{roomId}/slots/list`
  - `20%` -> `GET /_info`

Запуск:

```bash
make up
make seed
make loadtest
```

С сохранением отчёта:

```bash
make loadtest-report
```

Отчёт сохраняется в:
- `loadtest/results/latest.txt`

## 📊 Результаты нагрузочного тестирования

| Метрика | Значение |
|---|---|
| Test Date | `2026-04-05` |
| Duration | `60s` |
| Target RPS | `100` |
| Total Requests | `6003` |
| Success Rate | `100.00%` |
| Failed Requests | `0 (0.00%)` |
| Avg Latency | `1.39 ms` |
| p50 | `1.48 ms` |
| p95 | `2.10 ms` |
| Max | `11.47 ms` |

Краткий вывод:
- выдержан профиль `100 RPS` без ошибок (`http_req_failed=0.00%`)
- SLA по успешности `99.9%` выполнен (`checks=100%`, `http_req_failed<0.1%`)
- латентность низкая (p95 `2.10 ms`, существенно ниже порога `500 ms`)

## 🛣️ API маршруты

### Public
- `GET /_info`
- `POST /dummyLogin`
- `POST /register`
- `POST /login`

### Protected (`Authorization: Bearer <token>`)
- `POST /rooms/create`
- `GET /rooms/list`
- `POST /rooms/{roomId}/schedule/create`
- `GET /rooms/{roomId}/slots/list`
- `POST /bookings/create`
- `GET /bookings/my`
- `POST /bookings/{bookingId}/cancel`
- `GET /bookings/list`

## 🏗️ Структура проекта

```text
.
├── cmd/
│   ├── main.go
│   └── swagger.go
├── config/
├── db/
│   ├── migrations/
│   └── seeds/
├── internal/
│   ├── domain/
│   ├── http/
│   │   ├── dto/
│   │   └── handlers/
│   ├── middleware/
│   ├── services/
│   └── storage/
├── loadtest/
│   └── k6.js
├── api.yaml
├── Makefile
└── .golangci.yaml
```

## 🔧 Технические детали

- Язык: Go `1.25.5`
- Роутер: `github.com/go-chi/chi/v5`
- БД: PostgreSQL `17` (`pgx/v5`)
- Миграции: `golang-migrate`
- Аутентификация: JWT (`HS256`)
- Пароли: salted `sha256`
- Логи: `slog` + `zap` (`samber/slog-zap`)
- Архитектура: `handler -> service -> repository`


## 👨‍💻 Автор

- Telegram: [@zag1rov](https://t.me/zag1rov)
- GitHub: [A1imuhammad](https://github.com/A1imuhammad)
