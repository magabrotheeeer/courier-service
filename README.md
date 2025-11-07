## Быстрый запуск приложения c использованием Taskfile
1) Склонировать и перейти

`git clone <repo-url>`

`cd course-go-avito-magabrotheeeer`

2) Создать .env

`cp .env.example .env`

3) Поднять Postgres и применить миграции

`task app:up`

4) Запустить сервис

`go run ./cmd/service-courier/main.go`

Можно указать `port` через флаг `--port`. Например: `go run ./cmd/service-courier --port 1111`.

В таком случае будет порт 1111, несмотря на то, что в .env-файле указан 8080.

## Если нет Taskfile
1) Склонировать и перейти

`git clone <repo-url>`

`cd course-go-avito-magabrotheeeer`

2) Создать .env

`cp .env.example .env`

3) Поднимаем Postgres через Docker Compose 

`docker compose up -d postgres`

4) Устанавливаем goose

`go install github.com/pressly/goose/v3/cmd/goose@latest`

5) Применяем миграции

`export GOOSE_DRIVER=postgres`

`export GOOSE_DBSTRING="<ваша строка подключения>"`

`goose -dir ./migrations up`

Если Windows PowerShell

`$env:GOOSE_DRIVER="postgres"`

`$env:GOOSE_DBSTRING="<ваша строка подключения>"`

`goose -dir ./migrations up`

6) Запускаем сервис

`go run ./cmd/service-courier/main.go`

или переопределяем порт:

`go run ./cmd/service-courier/main.go --port 1111`
