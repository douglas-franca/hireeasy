.PHONY: test lint fmt generate db-create db-drop db-reset

test:
	GOCACHE=$(CURDIR)/.gocache go test ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -w cmd internal

generate:
	sqlc generate

db-create:
	go run ./cmd/dbmanager create

db-drop:
	go run ./cmd/dbmanager drop --force

db-reset:
	go run ./cmd/migrate reset --force

migrate:
	go run ./cmd/migrate up