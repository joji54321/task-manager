include .env

MIGRATIONS_DIR ?= migrations/mysql
MYSQL_HOST ?= localhost
MYSQL_PORT ?= $(MYSQL_HOST_PORT)
MYSQL_DB ?= $(MYSQL_DATABASE)
MYSQL_DSN ?= mysql://$(MYSQL_USER):$(MYSQL_PASSWORD)@tcp($(MYSQL_HOST):$(MYSQL_PORT))/$(MYSQL_DB)?multiStatements=true
STEPS ?= 1

.PHONY: help test test-integration swagger migrate-up migrate-down migrate-force migrate-version migrate-create

help:
	@echo "Available targets:"
	@echo "  make test"
	@echo "  make test-integration"
	@echo "  make swagger"
	@echo "  make migrate-up"
	@echo "  make migrate-down STEPS=1"
	@echo "  make migrate-force VERSION=1"
	@echo "  make migrate-version"
	@echo "  make migrate-create NAME=create_table_name"

test:
	GOCACHE=/tmp/go-build go test ./...

test-integration:
	GOCACHE=/tmp/go-build go test -tags=integration ./internal/storage/mysql

swagger:
	go run github.com/swaggo/swag/cmd/swag init -g cmd/api/main.go --parseInternal

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(MYSQL_DSN)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(MYSQL_DSN)" down $(STEPS)

migrate-force:
	@test -n "$(VERSION)" || (echo "VERSION is required, example: make migrate-force VERSION=1" && exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$(MYSQL_DSN)" force $(VERSION)

migrate-version:
	migrate -path $(MIGRATIONS_DIR) -database "$(MYSQL_DSN)" version

migrate-create:
	@test -n "$(NAME)" || (echo "NAME is required, example: make migrate-create NAME=add_user_index" && exit 1)
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)
