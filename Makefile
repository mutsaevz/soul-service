run:
	go run ./cmd/api

build:
	go build ./...

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal ./tests

vet:
	go vet ./...

tidy:
	go mod tidy

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

clean:
	docker compose down -v
