# SOUL

SOUL — модульный монолит для живого AI-персонажа с постоянной памятью, эмоциональным состоянием, симуляцией жизни, социальными связями и новостным контекстом. Professional Digital Twin Зубайра будет реализован после обязательной функциональности тестового задания.

## Стек

- Go 1.25+, Gin, GORM
- PostgreSQL 17, Redis 7
- Goose migrations
- React, TypeScript, Vite
- Docker Compose

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

API:

- `GET /health`
- `GET /ready`
- `GET /api/v1/ping`

Локальный backend:

```bash
go run ./cmd/api
```

Frontend:

```bash
cd web
npm install
npm run dev
```

## Команды

```bash
make build
make test
make fmt
make vet
make docker-up
make docker-down
```
