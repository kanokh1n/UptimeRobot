include .env
export

up:
	docker-compose up -d
stop:
	docker-compose down
logs:
	docker-compose logs -f
run:
	cd services/monitor-api && go run ./cmd/monitor-api