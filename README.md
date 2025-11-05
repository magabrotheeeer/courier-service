## Быстрый запуск приложения
1) склонировать и перейти

`git clone <repo-url>`

`cd course-go-avito-magabrotheeeer`

2) создать .env

`cp .env.example .env`

3) поднять Postgres и применить миграции (через Task)

`task app:up`

4) запустить сервис

`go run ./cmd/service-courier/main.go`

Можно указать `port` через флаг `--port`. Например: `go run ./cmd/service-courier --port 1111`.

В таком случае будет порт 1111, несмотря на то, что в .env-файле указан 8080.