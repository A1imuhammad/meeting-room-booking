SHELL := /bin/bash
COMPOSE_PROJECT_NAME ?= meeting-room-booking

.PHONY: up down logs seed test swagger lint loadtest loadtest-report

up:
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) docker compose up --build -d

down:
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) docker compose down

logs:
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) docker compose logs -f --tail=200

seed:
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) docker compose exec -T db psql -U root -d room_meetings_db < db/seeds/test_data.sql

test:
	GOCACHE=/tmp/go-build-cache go test ./...

swagger:
	swag init -g cmd/main.go -o docs --parseDependency --parseInternal

lint:
	golangci-lint run ./...

loadtest:
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) COMPOSE_PROFILES=loadtest docker compose run --rm k6 run /scripts/k6.js

loadtest-report:
	mkdir -p loadtest/results
	COMPOSE_PROJECT_NAME=$(COMPOSE_PROJECT_NAME) COMPOSE_PROFILES=loadtest docker compose run --rm k6 run /scripts/k6.js | tee loadtest/results/latest.txt
