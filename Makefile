up:
	cd deployment && docker compose up -d
	
rebuild:
	cd deployment && docker compose up -d --build

down:
	cd deployment && docker compose down

migrate:
	cd deployment && docker compose run --build migrator-$(service)

migrate-down:
	cd deployment && docker compose run -e MIGRATE_DIRECTION=down --build migrator-$(service)

logs-auth:
	cd deployment && docker compose logs auth

logs-tasks:
	cd deployment && docker compose logs tasks

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

dashboard-pull:
	curl -sf localhost:3000/api/dashboards/uid/todo-services \
		| jq '.dashboard | .id = null | .version = 1' \
		> deployment/observability/grafana/dashboards/todo.json

generate:
	go generate ./...

tidy:
	go fmt ./...
	go vet ./...
	go mod tidy
