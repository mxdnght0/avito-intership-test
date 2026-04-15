COMPOSE_FILE=docker-compose.yml

APP_SERVICE=app-container
DB_SERVICE=postgres-container

up:
	docker-compose -f $(COMPOSE_FILE) up -d --build

down:
	docker-compose -f $(COMPOSE_FILE) down

# make seed OUTDIR=...
seed:
	@OUTDIR=$(OUTDIR); \
	if [ -z "$$OUTDIR" ]; then \
		echo "Usage: make seed OUTDIR=<outdir>"; \
		exit 1; \
	fi; \
	go run ./seed/seed.go $$OUTDIR

e2e:
	go test ./e2e/...

test:
	go test ./internal/...

# make load ROOM_ID=... DATE=...
load:
	@ROOM_ID=$(ROOM_ID); \
	DATE=$(DATE); \
	if [ -z "$$ROOM_ID" ] || [ -z "$$DATE" ]; then \
		echo "Usage: make load ROOM_ID=<room-id> DATE=<date>"; \
		exit 1; \
	fi; \
	go run ./loadtesting/load_testing.go $$ROOM_ID $$DATE

.PHONY: up down ps seed e2e load test