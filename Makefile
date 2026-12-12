.PHONY: all migrate-up migrate-status migrate-down sqlc-generate install

all: migrate-up sqlc-generate install

migrate-up:
	goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up -dir sql/schema

migrate-status:
	goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" status -dir sql/schema

migrate-down:
	goose postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" down -dir sql/schema

sqlc-generate:
	sqlc generate

install:
	go install .
