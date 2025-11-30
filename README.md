# Service-Courier
## Быстрый запуск

0) Предусловия:
- Docker + Docker Compose

- Go (для запуска сервиса локально)

- (опц.) Task (go install github.com/go-task/task/v3/cmd/task@latest)

1) Клонирование:
```bash
git clone <repo-url>
cd course-go-avito-magabrotheeeer
```

2) .env:
```bash
cp .env.example .env
```

### Вариант с Taskfile
3) Поднять Postgres и накатить миграции:
```bash
task app:up
```
### Вариант без Taskfile
3) Поднять Postgres и накатить миграции:
```bash
docker compose up -d postgres migrator
# или просто
docker compose up -d
```
4) Запустить сервис
```bash
go run ./cmd/service-courier/main.go
# или переопределить порт флагом (имеет приоритет над .env)
go run ./cmd/service-courier/main.go --port 1111
```

## Запуск тестов

1) Только юнит-тесы:

```bash
go test ./... -v
```

2) Только интеграционные:

```bash
go test -tags=integration ./internal/integration -v
```

3) И юнит, и интеграционные:

```bash
go test -tags=integration ./... -v
```
