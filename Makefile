APP_NAME := auth-service
ifneq (,$(wildcard .env))
include .env
export
endif

DB_URL:= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: run build test fmt vet clean migrate-up migrate-down migrate-create help

run: 
	go run ./cmd/server
	
build:
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test ./... -v

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -rf bin

lint:
	golangci-lint run

docker-up:
	docker compose up -d

docker-down:
	docker compose down 

docker-logs:
	docker compose logs -f

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

migrate-version:
	migrate -path migrations -database "$(DB_URL)" version
	
migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(VERSION)

help:
	@echo "Available commands:"
	@echo "  make run"
	@echo "  make build"
	@echo "  make test"
	@echo "  make fmt"
	@echo "  make vet"
	@echo "  make migrate-up"
	@echo "  make migrate-down"
	@echo "  make migrate-create name=create_users"
	@echo "  make clean"
