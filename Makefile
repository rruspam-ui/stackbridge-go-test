include .env
export

MIGRATE_IMAGE := migrate/migrate:v4.18.1
POSTGRES_DSN_DOCKER := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@host.docker.internal:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: run build tidy fmt lint swag-gen \
        migrate-up migrate-down migrate-create migrate-force \
        docker-deps-up docker-deps-down docker-up docker-down docker-logs

run: ## run the app natively (expects `make docker-deps-up` first; app applies migrations itself on startup)
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

fmt:
	gofmt -s -w .

lint:
	golangci-lint run ./...

swag-gen: ## regenerate docs/ from handler/dto annotations
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# The app applies pending migrations itself on startup (internal/migrator) --
# these targets are only for manual/debug use (rollback, scaffolding new
# migration files). They run via the migrate/migrate Docker image (not a
# host-installed CLI), so local dev needs nothing beyond Go + Docker.
# host.docker.internal reaches the Postgres port published by `docker-deps-up`.
migrate-up:
	docker run --rm -v $(PWD)/migrations:/migrations $(MIGRATE_IMAGE) \
		-path=/migrations -database "$(POSTGRES_DSN_DOCKER)" up

migrate-down:
	docker run --rm -v $(PWD)/migrations:/migrations $(MIGRATE_IMAGE) \
		-path=/migrations -database "$(POSTGRES_DSN_DOCKER)" down 1

migrate-create: ## make migrate-create name=add_something
	docker run --rm -v $(PWD)/migrations:/migrations $(MIGRATE_IMAGE) \
		create -ext sql -dir /migrations -seq $(name)

migrate-force: ## make migrate-force version=1
	docker run --rm -v $(PWD)/migrations:/migrations $(MIGRATE_IMAGE) \
		-path=/migrations -database "$(POSTGRES_DSN_DOCKER)" force $(version)

docker-deps-up: ## Postgres only, for local `make run` dev loop
	docker compose up -d postgres

docker-deps-down:
	docker compose down

docker-up: ## full stack: postgres + app (app migrates itself), all in Docker
	docker compose --profile full up --build -d

docker-down:
	docker compose --profile full down

docker-logs:
	docker compose logs -f app
