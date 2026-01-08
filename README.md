# Service-Courier
## Быстрый запуск

1) Клонирование:
```bash
git clone <repo-url>
cd course-go-avito-magabrotheeeer
```

2) .env:
```bash
cp .env.example .env
```

3) Запуск:
```bash
docker compose up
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
