up:
	docker compose up -d
rebuild:
	docker compose up -d --build
down:
	docker compose down
migrate:
	docker compose up migrate --build 
logs:
	docker compose logs -f

tidy:
	go fmt ./...
	go vet ./...
	go mod tidy
