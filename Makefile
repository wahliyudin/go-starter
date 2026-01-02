dev-up:
	 docker compose -f docker-compose.dev.yml up --build

dev-down:
	 docker compose -f docker-compose.dev.yml down -v

prod-up:
	 docker compose -f docker-compose.prod.yml up --build -d

prod-down:
	 docker compose -f docker-compose.prod.yml down

test:
	 go test ./...

test-race:
	 go test -race ./...

lint:
	 golangci-lint run

swag:
	 swag init -g cmd/api/main.go -o docs

migrate-up:
	 migrate -path internal/db/migrate/migrations -database "$$DB_DSN" up

migrate-down:
	 migrate -path internal/db/migrate/migrations -database "$$DB_DSN" down

build:
	 go build -o bin/api ./cmd/api
