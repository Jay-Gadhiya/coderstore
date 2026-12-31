.PHONY: build build-migrate run migrate-up migrate-down migrate-status clean

build:
	@go build -o bin/api ./cmd/api

build-migrate:
	@go build -o bin/migrate ./cmd/migrate

run: build
	@./bin/api

migrate-up:
	@go run ./cmd/migrate up

migrate-down:
	@go run ./cmd/migrate down

migrate-status:
	@go run ./cmd/migrate status

clean:
	@go clean
	@rm -rf bin
