include .env
export

GOOSE = goose -dir services/monitor-api/migrations/postgres postgres "host=$(DATABASE_HOST) port=$(DATABASE_PORT) user=$(DATABASE_USER) password=$(DATABASE_PASSWORD) dbname=$(DATABASE_NAME) sslmode=disable"

up:
	docker-compose up -d
stop:
	docker-compose down
logs:
	docker-compose logs -f
run:
	cd services/monitor-api && go run ./cmd/monitor-api
migrate-up:
	$(GOOSE) up
migrate-down:
	$(GOOSE) down
migrate-status:
	$(GOOSE) status

