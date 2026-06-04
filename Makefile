up:
	docker compose up -d
rebuild:
	docker compose up -d --build
down:
	docker compose down
migrate:
	export MIGRATE_DIRECTION=up && docker compose up migrate --build 
migrate-down:
	export MIGRATE_DIRECTION=down && docker compose up migrate --build

logs:
	docker compose logs -f

tidy:
	go fmt ./...
	go vet ./...
	go mod tidy
