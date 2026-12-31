# Гофермарт

Накопительная система лояльности «Гофермарт» — HTTP API на Go: регистрация и аутентификация пользователей, приём номеров заказов, начисление и списание баллов лояльности через внешнюю систему расчёта начислений.

## Требования

- Go 1.27 или новее;
- PostgreSQL;
- утилита `migrate` (необязательно — миграции применяются и при старте сервиса);
- внешняя система расчёта начислений (для локального запуска подойдёт любой сервис, реализующий протокол из раздела «Взаимодействие с системой расчёта начислений»).

## Сборка и запуск

Сборка:

```powershell
go build ./...
go build -o gophermart.exe ./cmd/gophermart
```

В Linux/macOS имя бинарника можно указать без расширения:

```bash
go build -o gophermart ./cmd/gophermart
```

Перед первым запуском создайте БД (см. раздел «База данных»). Все параметры запуска обязательны: адрес сервера, строка подключения к БД, секретный ключ и адрес системы расчёта начислений.

Запуск с флагами:

```powershell
$env:POSTGRES_USER = "gopher"
$env:POSTGRES_PASSWORD = "<пароль>"
$env:POSTGRES_DB = "gophermart"
$dsn = "postgres://$($env:POSTGRES_USER):$($env:POSTGRES_PASSWORD)@localhost:5432/$($env:POSTGRES_DB)?sslmode=disable"

.\gophermart.exe -a "localhost:8080" -d $dsn -s "<секретный ключ>" -r "http://localhost:8081"
```

Запуск через переменные окружения (PowerShell):

```powershell
$env:RUN_ADDRESS = "localhost:8080"
$env:DATABASE_URI = "postgres://<пользователь>:<пароль>@localhost:5432/gophermart?sslmode=disable"
$env:SECRET_KEY = "<секретный ключ>"
$env:ACCRUAL_SYSTEM_ADDRESS = "http://localhost:8081"

go run ./cmd/gophermart
```

Те же переменные в bash:

```bash
export RUN_ADDRESS=localhost:8080
export DATABASE_URI="postgres://<пользователь>:<пароль>@localhost:5432/gophermart?sslmode=disable"
export SECRET_KEY="<секретный ключ>"
export ACCRUAL_SYSTEM_ADDRESS="http://localhost:8081"

go run ./cmd/gophermart
```

Проверка, что сервер поднялся:

```bash
curl http://localhost:8080/
# Server started :)
```

При старте сервис автоматически применяет встроенные миграции к БД (`internal/config/db/migrations`).

## Конфигурация

Каждый параметр можно задать флагом или переменной окружения. Все параметры обязательны: если значение не задано ни одним способом, сервис завершится с ошибкой. Если заданы оба источника, приоритет у переменной окружения.

| Переменная окружения | Флаг | Описание | Пример |
| --- | --- | --- | --- |
| `RUN_ADDRESS` | `-a`, `--addr` | адрес и порт запуска HTTP-сервера | `localhost:8080`, `:8080` |
| `DATABASE_URI` | `-d`, `--data-base` | строка подключения к PostgreSQL | `postgres://user:pass@localhost:5432/gophermart?sslmode=disable` |
| `SECRET_KEY` | `-s`, `--secret-key` | секретный ключ для подписи cookie аутентификации | длинная случайная строка, например `openssl rand -hex 32` |
| `ACCRUAL_SYSTEM_ADDRESS` | `-r`, `--accrual-system-address` | базовый адрес системы расчёта начислений | `http://localhost:8081` |

`SECRET_KEY` используется для подписи cookie `gophermart_cookie` (HMAC-SHA256). Cookie живёт 15 минут, имеет флаги `HttpOnly` и `SameSite=Lax`. При смене ключа ранее выданные cookie перестают проходить проверку, и пользователям придётся войти заново.

## База данных

### Создание пользователя и БД

Пример через переменные окружения (значения подставьте свои).

PowerShell:

```powershell
$env:POSTGRES_USER = "gopher"
$env:POSTGRES_PASSWORD = "<пароль>"
$env:POSTGRES_DB = "gophermart"

psql -U postgres -c "CREATE USER $env:POSTGRES_USER WITH PASSWORD '$env:POSTGRES_PASSWORD';"
psql -U postgres -c "CREATE DATABASE $env:POSTGRES_DB OWNER $env:POSTGRES_USER;"
```

bash:

```bash
export POSTGRES_USER=gopher
export POSTGRES_PASSWORD="<пароль>"
export POSTGRES_DB=gophermart

psql -U postgres -c "CREATE USER $POSTGRES_USER WITH PASSWORD '$POSTGRES_PASSWORD';"
psql -U postgres -c "CREATE DATABASE $POSTGRES_DB OWNER $POSTGRES_USER;"
```

Вариант через Docker:

```bash
docker run --name gophermart-postgres \
  -e POSTGRES_USER="$POSTGRES_USER" \
  -e POSTGRES_PASSWORD="$POSTGRES_PASSWORD" \
  -e POSTGRES_DB="$POSTGRES_DB" \
  -p 5432:5432 -d postgres:16
```

Строка подключения собирается из этих же переменных:

```powershell
$env:DATABASE_URI = "postgres://$($env:POSTGRES_USER):$($env:POSTGRES_PASSWORD)@localhost:5432/$($env:POSTGRES_DB)?sslmode=disable"
```

### Миграции

Миграции встроены в бинарник и применяются автоматически при запуске сервиса. Создаются таблицы `users`, `orders`, `withdrawals`.

При необходимости миграции можно применять вручную утилитой `migrate`:

```powershell
migrate -database $env:DATABASE_URI -path internal/config/db/migrations up
migrate -database $env:DATABASE_URI -path internal/config/db/migrations down 1
migrate create -ext sql -dir internal/config/db/migrations -format "20060102150405" -tz "Europe/Moscow" create_table
```

## Взаимодействие с системой расчёта начислений

Базовый адрес задаётся `ACCRUAL_SYSTEM_ADDRESS` или флагом `-r`. Для проверки статуса заказа сервис делает запрос:

```
GET {ACCRUAL_SYSTEM_ADDRESS}/api/orders/{number}
Content-Length: 0
```

Таймаут запроса — 30 секунд. Ожидаемые ответы:

- `200` — JSON `{"order": "<number>", "status": "<статус>", "accrual": <баллы>}` (поле `accrual` может отсутствовать);
- `204` — заказ ещё не зарегистрирован в системе расчёта;
- `429` — превышен лимит запросов, сервис учитывает заголовок `Retry-After` (в секундах, по умолчанию 60);
- `500` — внутренняя ошибка системы расчёта.

Статусы системы расчёта: `REGISTERED`, `PROCESSING`, `INVALID`, `PROCESSED`. Внутренние статусы заказов в API: `NEW`, `PROCESSING`, `INVALID`, `PROCESSED`.

Заказы, принятые через `POST /api/user/orders`, ставятся в фоновую очередь и опрашиваются до получения окончательного статуса (`INVALID` или `PROCESSED`). При статусе `PROCESSED` начисление зачисляется на баланс пользователя. Если система расчёта недоступна, сервис продолжает работать, а заказы остаются в статусах `NEW`/`PROCESSING` до следующей успешной проверки.

## API

Базовый URL: `http://{RUN_ADDRESS}`. Тело запросов ограничено 1024 байтами (при превышении — `413`). Поддерживается gzip-сжатие ответов. Ошибки возвращаются текстом.

Защищённые эндпоинты требуют cookie `gophermart_cookie`, которая устанавливается при регистрации и входе (`POST /api/user/register`, `POST /api/user/login`). Без валидной cookie возвращается `401`.

### Сводка

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/` | проверка доступности сервера (`Server started :)`) |
| `POST` | `/api/user/register` | регистрация пользователя |
| `POST` | `/api/user/login` | аутентификация пользователя |
| `POST` | `/api/user/orders` | загрузка номера заказа |
| `GET` | `/api/user/orders` | список заказов пользователя |
| `GET` | `/api/user/balance` | текущий баланс |
| `POST` | `/api/user/balance/withdraw` | списание баллов |
| `GET` | `/api/user/withdrawals` | история списаний |

### `POST /api/user/register`

Регистрация по паре логин/пароль, логин должен быть уникальным. При успехе сразу выставляется cookie аутентификации.

Запрос:

```json
{
  "login": "<login>",
  "password": "<password>"
}
```

Коды ответа: `200` — зарегистрирован и аутентифицирован; `400` — неверный формат или пустые логин/пароль; `409` — логин уже занят; `413` — тело слишком большое; `500` — внутренняя ошибка.

### `POST /api/user/login`

Запрос:

```json
{
  "login": "<login>",
  "password": "<password>"
}
```

Коды ответа: `200` — аутентифицирован (выставляется cookie); `400` — неверный формат; `401` — неверная пара логин/пароль; `413`; `500`.

### `POST /api/user/orders`

Требует аутентификации. Тело — номер заказа простым текстом (`Content-Type: text/plain`), только цифры, проверяется по алгоритму Луна.

```
12345678903
```

Коды ответа: `202` — новый заказ принят в обработку; `200` — заказ уже был загружен этим пользователем; `400` — пустое тело или неверный формат; `401` — не аутентифицирован; `409` — заказ уже загружен другим пользователем; `413`; `422` — неверный номер заказа (не цифры или не проходит алгоритм Луна); `418` — заказ сохранён, но внутренняя очередь обработки переполнена; `500`.

### `GET /api/user/orders`

Требует аутентификации. Возвращает заказы пользователя, отсортированные по времени загрузки (сначала новые).

Ответ `200` (`Content-Type: application/json`):

```json
[
  {
    "number": "9278923470",
    "status": "PROCESSED",
    "accrual": 500,
    "uploaded_at": "2020-12-10T15:15:45+03:00"
  },
  {
    "number": "12345678903",
    "status": "PROCESSING",
    "uploaded_at": "2020-12-10T15:12:01+03:00"
  }
]
```

Статусы: `NEW`, `PROCESSING`, `INVALID`, `PROCESSED`; `accrual` присутствует только при наличии начисления; дата в формате RFC3339. Коды: `200`; `204` — заказов нет; `401`; `500`.

### `GET /api/user/balance`

Требует аутентификации. Ответ `200`:

```json
{
  "current": 500.5,
  "withdrawn": 42
}
```

`current` — текущий баланс баллов, `withdrawn` — всего списано за всё время. Коды: `200`, `401`, `500`.

### `POST /api/user/balance/withdraw`

Требует аутентификации. Запрос:

```json
{
  "order": "2377225624",
  "sum": 751
}
```

`order` — номер заказа (только цифры, проверяется по алгоритму Луна), `sum` — сумма баллов к списанию (> 0).

Коды ответа: `200` — списание выполнено; `400` — пустой номер или сумма ≤ 0; `401`; `402` — недостаточно средств; `413`; `422` — неверный номер заказа; `500`.

### `GET /api/user/withdrawals`

Требует аутентификации. Возвращает списания пользователя, отсортированные по времени (сначала новые).

Ответ `200`:

```json
[
  {
    "order": "2377225624",
    "sum": 500,
    "processed_at": "2020-12-09T16:09:57+03:00"
  }
]
```

Коды: `200`; `204` — списаний нет; `401`; `500`.

### Пример работы с API

```bash
# регистрация (сохраняем cookie)
curl -i -c cookies.txt -X POST http://localhost:8080/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"login":"user","password":"pass"}'

# загрузка заказа
curl -i -b cookies.txt -X POST http://localhost:8080/api/user/orders \
  -H "Content-Type: text/plain" \
  -d '12345678903'

# список заказов
curl -i -b cookies.txt http://localhost:8080/api/user/orders

# баланс
curl -i -b cookies.txt http://localhost:8080/api/user/balance
```

В PowerShell вместо `curl` используйте `curl.exe` с теми же аргументами.

## Тесты

```powershell
go test ./...
go test -coverprofile="cover.out" ./...
go tool cover -html cover.out
```

Для прохождения теста миграций (`internal/config/db/run_migrations_test.go`) нужна локальная PostgreSQL: тест подключается к БД по строке вида `postgres://<пользователь>:<пароль>@localhost:5432/<база>?sslmode=disable`. Создайте пользователя и базу с параметрами из этой строки (или поправьте строку подключения в тесте под свои значения). Остальные тесты используют моки и реальная БД им не требуется.

# Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m master template https://github.com/yandex-praktikum/go-musthave-diploma-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/master .github
```

Затем добавьте полученные изменения в свой репозиторий.
