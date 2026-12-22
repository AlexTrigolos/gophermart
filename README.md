# Покрытие тестами

`go test -coverprofile="cover.out" ./...`
`go tool cover -html cover.out`

# Миграции

`migrate create -ext sql -dir internal/config/db/migrations -format "20060102150405" -tz "Europe/Moscow" create_table`

`migrate -database "postgres://gopher:gopherpassword@localhost:5432/gophermart?sslmode=disable" -path internal/config/db/migrations up`

# Для удачного прохождения тестов определены настройки БД

Неоходимы пользователь - gopher:gopherpassword
И База данны - gophermart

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
