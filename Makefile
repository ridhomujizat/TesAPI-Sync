.PHONY: build test vet web-install web-build run compose-up compose-down

build: web-build
	go build -o bin/tesapi-sync ./cmd/server
	go build -o bin/tesapi-sync-admin ./cmd/tesapi-sync

test:
	go test -race ./...

vet:
	go vet ./...

web-install:
	npm --prefix web install

web-build:
	npm --prefix web run build

run:
	@set -a; . ./.env; set +a; exec go run ./cmd/server

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down
