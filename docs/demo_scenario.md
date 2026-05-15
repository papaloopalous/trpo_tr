# Сценарий Демонстрации

## Запуск

```bash
docker compose up --build
```

Открыть:

- фронт: `http://localhost:8080`;
- Swagger: `http://localhost:8080/swagger`;
- Prometheus: `http://localhost:9090`;
- Grafana: `http://localhost:3000`.

## Данные Для Ввода

Аудитория:

```text
Название: Лекционная 204
Корпус: Главный
Этаж: 2
Мест: 40
Оборудование: проектор, доска
```

Повторить тот же ввод, чтобы показать ошибку:

```text
room already exists
```

Бронирование:

```text
Тема: Семинар по проектированию
Организатор: Иван Петров
Почта: ivan@example.com
Участников: 12
Начало: завтрашняя дата, 10:00
Конец: завтрашняя дата, 11:30
```

Повторить бронирование на то же время, чтобы показать ошибку:

```text
room is already booked for this time
```

## Логи

Docker logs:

```bash
docker compose logs app
```

Файл логов:

```bash
tail -n 20 logs/app.log
```

## Тесты

Unit и обычные тесты:

```bash
make test
```

Покрытие с HTML:

```bash
make coverage
```

Интеграционные тесты через testcontainers:

```bash
make integration
```
