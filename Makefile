.PHONY:help build run dev lint migrate-up migrate-down format docs-generate

help:
	@echo "Available commands:"
	@echo " make build           -build application"
	@echo " make run             -run the application"
	@echo " make dev             -run application in devlopment mode"
	@echo " make lint            -run linter on the code base"
	@echo " make migrate-up      -apply database migrations"
	@echo " make migrate-down    -Rollback data base migrations"
	@echo " make format            -run for formatting"

build:
	go build -o bin/app ./cmd/api

run:
	go run ./cmd/api

dev:
	go run ./cmd/api

lint: format
	golangci-lint run .\...

format:
	@gofmt -s -w .
	@goimports -w .

migrate-up:
	migrate -path db/migrations -database  "postgresql://postgres:password@localhost:5432/shop?sslmode=disable" up

migrate-down:
	migrate -path db/migrations -database  "postgresql://postgres:password@localhost:5432/shop?sslmode=disable" down

docker-up:
	docker compose -f docker/docker-compose.yml up -d

docker-down:
	docker compose -f docker/docker-compose.yml down

docs-generate:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal --exclude .git,docs,docker,db
graph-generate:
	@go get github.com/99designs/gqlgen@latest
	@go run github.com/99designs/gqlgen generate

