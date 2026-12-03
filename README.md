# Телефонная книга

Go + PostgreSQL, минималистичный интерфейс на HTML/CSS/JavaScript.

## Запуск

```sh
make up
```

Открыть http://localhost:5050. Docker Compose запускает PostgreSQL, применяет миграции и собирает приложение. Настройки базы берутся из `.env`: `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`. Для существующего каталога данных они должны совпадать с настройками созданной базы.

Для запуска Go отдельно:

```sh
export DATABASE_URL='postgres://test-user:test-user-password@localhost:5432/phonebook?sslmode=disable'
make postgres-up
make migrate-up
make phonebook-run
```

`HTTP_ADDR` по умолчанию `:5050`, `LOGGER_FOLDER` — `phonebook-app/out/logs`.

## Слои

Структура следует `golang-todoapp`, сокращена до одной функциональности:

- `internal/core/domain`: доменная модель и валидация, без JSON/SQL-тегов.
- `internal/features/phonebook/service`: сценарии CRUD и интерфейс репозитория.
- `repository/postgres`: SQL, транзакции, модель строки БД и преобразование в доменную модель.
- `transport/http`: HTTP-обработчики, request/response DTO и преобразования.
- `web`: встроенный через `go:embed` фронт с поиском, созданием, изменением и удалением.

Зависимости собираются в `cmd/phonebook/main.go`. Сервис не импортирует PostgreSQL или HTTP. Существующая схема со справочниками сохранена; создание и изменение выполняются в транзакции. Удаление контакта сохраняет записи справочников. Уникальность телефона проверяется по его строковому значению в БД.

## API

| Метод | Путь | Результат |
|---|---|---|
| GET | `/api/contacts` | Список, 200 |
| GET | `/api/contacts/{id}` | Контакт, 200 |
| POST | `/api/contacts` | Создание, 201 |
| PUT | `/api/contacts/{id}` | Полная замена полей, 200 |
| DELETE | `/api/contacts/{id}` | Удаление, 204 |

POST/PUT принимают `Content-Type: application/json`:

```json
{"fam":"Иванов","name":"Иван","otc":"Иванович","tel":"+79991234567","street":"Лесная","building":"1","building_k":"А","appr":12}
```

Ответ содержит эти поля и строковый `uid`. Обязательны `fam`, `name`, `tel`. Имя, фамилия, отчество и улица — до 25 символов, дом и корпус — до 10, телефон — до 20 символов и 3–15 цифр. Квартира — неотрицательное целое число. Ошибки: 400 (данные), 404 (не найден), 409 (телефон занят), 415 (Content-Type), 500 (сервер), формат `{"error":"сообщение"}`. PUT не является частичным обновлением.

## Проверка

```sh
go test ./...
```

Интеграционный тест репозитория запускается при заданном `TEST_DATABASE_URL`. Используйте отдельную пустую тестовую базу с применённой миграцией.
