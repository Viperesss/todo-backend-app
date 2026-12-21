include .env
export

export PROJECT_ROOT=$(shell pwd)

env-up:
	@docker compose up -d app-postgres 

env-down:
	@docker compose down app-postgres 

env-cleanup:
	@read -p "Очистить все volume файлы окружения? Опасность утери данных. [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down -v && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Отмена очистки окружения"; \
	fi

todoapp-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run cmd/todoapp/main.go

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create seq=init"; \
		exit 1; \
	fi; \

	docker compose run --rm app-postgres-migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(seq)"

env-port-forward:
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose down port-forwarder

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action=up"; \
		exit 1; \
	fi; \

	docker compose run --rm app-postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@app-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"${action}"

tests:
	@go test $$(go list ./... | while read pkg; do \
		dir=$$(go list -f '{{.Dir}}' $$pkg); \
		if ls $$dir/*_test.go >/dev/null 2>&1; then echo $$pkg; fi; \
	done)

tests-v:
	@go test -v $$(go list ./... | while read pkg; do \
		dir=$$(go list -f '{{.Dir}}' $$pkg); \
		if ls $$dir/*_test.go >/dev/null 2>&1; then echo $$pkg; fi; \
	done)

tests-service:
	@go test ./internal/features/users/service/...

tests-service-v:
	@go test ./internal/features/users/service/... -v

tests-http:
	@go test ./internal/features/users/transport/http/...

tests-http-v:
	@go test ./internal/features/users/transport/http/... -v
