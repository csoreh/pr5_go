# Практична робота 5. Incident Tracker

## Мета

Розробити REST API для обліку інцидентів мовою Go з використанням Gin, GORM і PostgreSQL. Навчитися підключати базу даних через Docker Compose, виконувати автоміграції та перевіряти вхідні дані.

## Завдання

1. Підняти PostgreSQL у Docker-контейнері.
2. Реалізувати API для створення, перегляду та зміни статусу інцидентів.
3. Налаштувати GORM і автоматичне створення таблиці.
4. Додати валідацію полів і фільтрацію списку за пріоритетом.

## Опис програми

Проєкт має модуль incident-tracker і використовує Go 1.27.1, Gin v1.12.0, GORM v1.31.2, драйвер PostgreSQL v1.6.3 і validator v10.30.1. Код розділено на частини:

- main.go - підключення до бази, автоміграція, налаштування Gin і запуск сервера.
- internal/incident/model.go - модель Incident і структури запитів.
- internal/incident/handler.go - HTTP-обробники та валідація.
- internal/storage/postgres.go - підключення до PostgreSQL через GORM.
- docker-compose.yml - конфігурація контейнера з базою даних.

Модель Incident містить поля:

- id - первинний ключ.
- title - назва інциденту, до 100 символів, обов'язкове.
- description - опис, текст, обов'язкове.
- priority - пріоритет, до 16 символів, індексоване поле.
- status - статус, до 16 символів, за замовчуванням open.
- created_at і updated_at - час створення та оновлення.

Під час створення title має бути від 3 до 100 символів, description не може бути порожнім, priority повинен мати одне зі значень low, medium, high або critical. Для зміни статусу дозволені значення open, in_progress, resolved і closed. Якщо валідація не пройдена, сервер повертає 400 і перелік полів з правилами, які не виконано.

Підключення до бази береться зі змінної середовища DATABASE_DSN. Якщо змінна не задана, використовується локальна адреса:

```
host=localhost port=5432 user=tracker password=tracker_pass dbname=incidents sslmode=disable
```

Пул з'єднань обмежений 10 відкритими з'єднаннями, час простою з'єднання - 5 хвилин. Після підключення виконується Ping, а в main - AutoMigrate для моделі Incident, яка створює таблицю incidents.

### Маршрути

- GET /health - перевірка роботи сервера, повертає {"status":"ok"}.
- GET /api/v1/incidents - список інцидентів, відсортований за created_at у зворотному порядку. Підтримує фільтр ?priority=.
- POST /api/v1/incidents - створення інциденту зі статусом open. Повертає 201 Created.
- GET /api/v1/incidents/:id - отримання інциденту за числовим ID.
- PATCH /api/v1/incidents/:id/status - зміна статусу інциденту.

Якщо ID не є числом, повертається 400. Якщо інцидент не знайдено, повертається 404. Внутрішні помилки бази даних повертаються з кодом 500.

### Docker

docker-compose.yml піднімає контейнер incident-tracker-db на основі postgres:16-alpine. Використовуються користувач tracker, пароль tracker_pass і база incidents. Порт 5432 прокинуто на хост, дані зберігаються в томі pgdata, додано healthcheck через pg_isready.

## Запуск

```
cd pr5_go
docker compose up -d
go run .
```

Зупинити базу:

```
docker compose down
```

Приклади запитів:

```
curl http://localhost:8080/health
```

```
curl http://localhost:8080/api/v1/incidents
```

```
curl -X POST http://localhost:8080/api/v1/incidents -H "Content-Type: application/json" -d "{\"title\":\"Падіння сервера\",\"description\":\"не відповідає\",\"priority\":\"high\"}"
```

```
curl http://localhost:8080/api/v1/incidents/1
```

```
curl -X PATCH http://localhost:8080/api/v1/incidents/1/status -H "Content-Type: application/json" -d "{\"status\":\"in_progress\"}"
```

## Результати виконання

Скріншот 1. Запуск контейнера PostgreSQL, запуск застосунку, підключення до бази, створення таблиці incidents, реєстрація маршрутів Gin і журнал запитів.

![Запуск застосунку та журнал запитів](screenshots/01_run.png)

На скріншоті видно, що контейнер incident-tracker-db успішно запущено, застосунок підключився до PostgreSQL і створив таблицю incidents. Gin зареєстрував маршрути /health, /api/v1/incidents, /api/v1/incidents/:id і /api/v1/incidents/:id/status та почав слухати порт 8080. У журналі також присутні запити до /health і /api/v1/incidents.

## Висновки

У роботі реалізовано API для обліку інцидентів з постійним зберіганням даних у PostgreSQL. Docker Compose спростив запуск бази даних, а GORM автоматично створив таблицю за моделлю та забезпечив виконання запитів.

Валідація через Gin і validator дозволяє відхиляти некоректні дані ще до звернення до бази. Фільтрація за пріоритетом і сортування за часом створення роблять список зручним для перегляду. Окремий маршрут для зміни статусу дозволяє вести інцидент від відкриття до закриття.
