# Meeting Room Booking API

## Что реализовано

- Авторизация:
  - `POST /dummyLogin` (обязательный по ТЗ)
  - `POST /register`
  - `POST /login`
- Управление переговорками и расписаниями:
  - `POST /rooms/create` (admin)
  - `GET /rooms/list` (admin, user)
  - `POST /rooms/{roomId}/schedule/create` (admin, только один раз на комнату)
- Работа со слотами:
  - `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD` (admin, user)
- Бронирования:
  - `POST /bookings/create` (user)
  - `GET /bookings/my` (user)
  - `POST /bookings/{bookingId}/cancel` (user)
  - `GET /bookings/list` (admin, c пагинацией)
- Технический эндпоинт:
  - `GET /_info` -> всегда `200 OK`.

## Соответствие `api.yaml`

- Контракты request/response приведены к `api.yaml`.
- Формат ошибок унифицирован:

```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "invalid request"
  }
}
```

- Основные коды ошибок:
  - `INVALID_REQUEST`
  - `UNAUTHORIZED`
  - `FORBIDDEN`
  - `ROOM_NOT_FOUND`
  - `SLOT_NOT_FOUND`
  - `SLOT_ALREADY_BOOKED`
  - `BOOKING_NOT_FOUND`
  - `SCHEDULE_EXISTS`
  - `INTERNAL_ERROR`

## Подход к формированию слотов

По ТЗ расписание переговорки создаётся один раз и дальше не изменяется.  
Выбран подход **on-demand генерации слотов**:

1. При запросе `GET /rooms/{roomId}/slots/list?date=...` сервис проверяет, есть ли слоты на дату.
2. Если слотов нет, берётся сохранённое расписание комнаты (дни недели + start/end).
3. Система генерирует слоты фиксированной длительности 30 минут.
4. Слоты сохраняются в БД с `ON CONFLICT DO NOTHING`, что делает генерацию идемпотентной.
5. В ответ возвращаются только свободные слоты (исключая `bookings.status='active'`).

Почему выбран этот подход:

- Простая эксплуатация: не нужен фоновый джоб и отдельный планировщик.
- Генерация только при реальном спросе.
- Хорошо подходит для тестового объёма нагрузки.

## Ограничения и масштаб (по ТЗ)

Целевые ограничения:

- до 50 переговорок
- до 1k слотов в день
- до 10k пользователей
- до 100k броней
- RPS 100
- SLI успешности 99.9%

Что сделано в коде для этого:

- Индексы:
  - `idx_slots_room_time(room_id, start_time)`
  - `idx_bookings_user(user_id)`
  - partial unique index на активную бронь слота:
    `unique_active_booking_per_slot WHERE status='active'`
- Защита от двойного бронирования:
  - проверка доступности в сервисе
  - дополнительная гарантия на уровне БД (уникальный partial index)
- Запросы списка слотов используют **диапазон по времени** (`start_time >= dayStart AND < dayEnd`), чтобы работал индекс, вместо `DATE(start_time)`.
- Для списка броней добавлена пагинация (`page`, `pageSize`, max `100`).

## Неизменяемость расписания

- В схеме БД `schedules.room_id` имеет `UNIQUE`, поэтому второе расписание для комнаты создать нельзя.
- Эндпоинта изменения расписания нет.
- При попытке повторного создания возвращается `409` с кодом `SCHEDULE_EXISTS`.

## Тесты

### Unit-тесты (бизнес-логика)

- `internal/services/auth/*_test.go`
- `internal/services/rooms/*_test.go`
- `internal/services/schedules/*_test.go`
- `internal/services/slots/*_test.go`
- `internal/services/booking/*_test.go`

### Интеграционные / E2E-тесты бизнес-сценариев

- `internal/e2e/booking_flows_test.go`
  - сценарий: создание переговорки -> создание расписания -> создание брони пользователем
  - сценарий: отмена брони пользователем и повторная доступность слота

### Запуск

```bash
GOCACHE=/tmp/go-build-cache go test ./...
```

Проверка покрытия:

```bash
GOCACHE=/tmp/go-build-cache go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```
