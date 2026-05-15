# Classroom Booking

Одиночный сервис на Go для бронирования учебных аудиторий. Проект сделан как учебная работа по ООП, паттернам, тестированию, REST API, PostgreSQL, логированию и мониторингу.

## Постановка Задачи

Предметная область: расписание и бронирование учебных аудиторий в корпусах учебного заведения.

Пользователь может:

- создать аудиторию;
- посмотреть список аудиторий;
- создать бронирование аудитории;
- посмотреть список бронирований;
- открыть одно бронирование по идентификатору;
- отменить бронирование;
- удалить бронирование;
- посмотреть документацию API в Swagger;
- посмотреть метрики в Prometheus и Grafana;
- проверить логи приложения в Docker и в файле.

## Входные И Выходные Данные

Создание аудитории:

```json
{
  "name": "Лекционная 204",
  "building": "Главный",
  "floor": 2,
  "capacity": 40,
  "equipment": ["проектор", "доска"]
}
```

Ответ:

```json
{
  "id": "uuid",
  "name": "Лекционная 204",
  "building": "Главный",
  "floor": 2,
  "capacity": 40,
  "equipment": ["проектор", "доска"],
  "created_at": "2026-05-15T10:00:00Z",
  "updated_at": "2026-05-15T10:00:00Z"
}
```

Создание бронирования:

```json
{
  "room_id": "uuid",
  "title": "Семинар по проектированию",
  "organizer": "Иван Петров",
  "email": "ivan@example.com",
  "participants": 12,
  "starts_at": "2030-05-15T10:00:00Z",
  "ends_at": "2030-05-15T11:30:00Z"
}
```

Ошибки возвращаются в формате:

```json
{
  "error": "room already exists"
}
```

## Ограничения Данных

- название аудитории от 3 до 80 символов;
- корпус от 1 до 60 символов;
- этаж от -2 до 50;
- вместимость от 1 до 300;
- одну и ту же аудиторию нельзя создать несколько раз, уникальность задаётся парой корпус, этаж, название;
- список оборудования до 20 элементов;
- название оборудования от 1 до 40 символов;
- тема бронирования от 3 до 120 символов;
- имя организатора от 2 до 80 символов;
- email от 5 до 120 символов и в формате email;
- участников от 1 до 300;
- количество участников не может превышать вместимость аудитории;
- длительность бронирования от 30 минут до 8 часов;
- бронирование можно создать только на будущее время;
- рабочие часы с 08:00 до 22:00;
- нельзя создать пересекающееся активное бронирование одной аудитории.

## Структура

Основные папки:

- [cmd/server](/home/papaloopalous/Desktop/trpo/cmd/server): точка входа приложения;
- [internal/domain](/home/papaloopalous/Desktop/trpo/internal/domain): сущности и интерфейсы предметной области;
- [internal/usecase](/home/papaloopalous/Desktop/trpo/internal/usecase): сценарии приложения, фасад и стратегии правил;
- [internal/adapters/db/postgres](/home/papaloopalous/Desktop/trpo/internal/adapters/db/postgres): PostgreSQL репозиторий;
- [internal/controller/http](/home/papaloopalous/Desktop/trpo/internal/controller/http): REST API и middleware;
- [pkg/logging](/home/papaloopalous/Desktop/trpo/pkg/logging): центральное логирование через `slog`;
- [pkg/metrics](/home/papaloopalous/Desktop/trpo/pkg/metrics): метрики Prometheus;
- [web](/home/papaloopalous/Desktop/trpo/web): простой фронт;
- [docs/openapi.yml](/home/papaloopalous/Desktop/trpo/docs/openapi.yml): OpenAPI документация;
- [deploy](/home/papaloopalous/Desktop/trpo/deploy): Prometheus и Grafana.

## ООП

В проекте больше 8 доменных типов: `BaseEntity`, `Equipment`, `Room`, `Person`, `Contact`, `User`, `TimeSlot`, `Booking`, `BookingStatus`, `BookingPolicy`.

Принципы ООП:

- инкапсуляция: создание и проверка объектов идут через конструкторы `NewRoom`, `NewUser`, `NewTimeSlot`, `NewBooking`;
- наследование: `Room` и `Booking` встраивают общий `BaseEntity`;
- множественное наследование: `User` встраивает `Person` и `Contact`;
- полиморфизм: правила бронирования реализуют общий интерфейс `BookingPolicy`;
- ассоциация: `Booking` связан с `Room` через `RoomID`;
- агрегация: `Room` содержит список `Equipment`.

## Паттерны

Обязательные два паттерна из списка:

- `Strategy`: интерфейс `BookingPolicy` и реализации `WorkingHoursPolicy`, `CapacityPolicy`, `ConflictPolicy`. Каждое правило бронирования можно менять и добавлять отдельно.
- `Facade`: `ClassroomFacade` в [internal/usecase/facade.go](/home/papaloopalous/Desktop/trpo/internal/usecase/facade.go) даёт HTTP слою простой набор методов и скрывает внутренний `BookingService`, политики и репозитории.

Дополнительно оставлен паттерн `Repository`: интерфейсы `RoomRepository` и `BookingRepository` отделяют бизнес-логику от PostgreSQL. Это не один из двух обязательных паттернов, а отдельный слой доступа к данным.

Почему паттерны сочетаются:

- фасад даёт контроллеру простой вход в приложение;
- внутри фасада сценарии используют стратегии правил;
- репозиторий скрывает детали PostgreSQL, поэтому стратегии и фасад не зависят от SQL кода.

## База Данных

Используется PostgreSQL.

Таблицы:

- `rooms`: аудитории;
- `bookings`: бронирования;
- `schema_migrations`: применённые миграции.

Уникальность аудитории защищена на двух уровнях:

- в usecase перед созданием вызывается `RoomExists`;
- в PostgreSQL есть уникальный индекс `idx_rooms_unique_identity` по `lower(name)`, `lower(building)`, `floor`.

## REST API

Основные endpoints:

- `GET /api/health`;
- `GET /api/rooms/`;
- `POST /api/rooms/`;
- `GET /api/bookings/`;
- `POST /api/bookings/`;
- `GET /api/bookings/{id}`;
- `PATCH /api/bookings/{id}/cancel`;
- `DELETE /api/bookings/{id}`;
- `GET /metrics`;
- `GET /swagger`;
- `GET /openapi.yml`.

Swagger UI доступен по адресу `http://localhost:8080/swagger`.

## Логирование

Логирование вынесено в отдельный модуль [pkg/logging](/home/papaloopalous/Desktop/trpo/pkg/logging).

Особенности:

- используется стандартный `slog`;
- формат логов JSON;
- все HTTP запросы логируются через middleware;
- логи пишутся одновременно в stdout и в файл;
- stdout виден через `docker compose logs app`;
- файл доступен как `./logs/app.log`;
- файл периодически перезаписывается через `LOG_REWRITE_INTERVAL`.

## Метрики И Grafana

Prometheus собирает метрики с `http://app:8080/metrics`.

Метрики:

- `http_requests_total`;
- `http_request_duration_seconds`;
- `rooms_created_total`;
- `bookings_created_total`.

Grafana поднимается автоматически в Docker Compose. Источник данных Prometheus и dashboard создаются через provisioning.

Адреса:

- Prometheus: `http://localhost:9090`;
- Grafana: `http://localhost:3000`;
- логин Grafana: `admin`;
- пароль Grafana: `admin`;
- dashboard: папка `TRPO`, панель `Classroom Booking`.

## Запуск

```bash
docker compose up --build
```

После запуска:

- фронт: `http://localhost:8080`;
- Swagger: `http://localhost:8080/swagger`;
- OpenAPI: `http://localhost:8080/openapi.yml`;
- метрики: `http://localhost:8080/metrics`;
- Prometheus: `http://localhost:9090`;
- Grafana: `http://localhost:3000`;
- файл логов: `./logs/app.log`.

Остановить проект:

```bash
docker compose down
```

Полностью удалить данные:

```bash
docker compose down -v
```

## Тестирование

Обычные тесты:

```bash
make test
```

Unit coverage с HTML отчётом:

```bash
make coverage
```

После команды создаются:

- `coverage.out`;
- `coverage.html`.

Unit coverage для бизнес-логики и конфига должен быть `100.0%`.

Интеграционные тесты:

```bash
make integration
```

Интеграционный тест использует `testcontainers`: сам поднимает PostgreSQL `postgres:17-alpine`, накатывает миграции, проверяет реальный PostgreSQL репозиторий, создание аудитории, запрет дубля, бронирование, поиск пересечения, обновление и удаление.

Для запуска интеграционных тестов должен быть доступен Docker. Если Docker недоступен в окружении, тест будет пропущен с понятным сообщением.
