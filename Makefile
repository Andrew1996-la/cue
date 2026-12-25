include .env
export

PROJECT_ROOT=$(shell pwd)

# Infrastructure

# start postgres
env-up:
	@docker compose up -d postgres

env-down:
	@docker compose down postgres

env-cleanup:
	@read -p "Удалить данные PostgreSQL? [y/N]: " confirm; \
	if [ "$$confirm" = "y" ]; then \
		docker compose down postgres socat && \
    		rm -rf ./out/postgres && \
		echo "Данные PostgreSQL успешно удалены"; \
	else \
		echo "Удаление отменено"; \
	fi 

# DB proxy

# connect to postgres from localhost 
socat-up:
	@docker compose up -d socat

socat-down:
	@docker compose down socat

# Migrations

migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Отсутствует необходимый параметр sec. Пример: make migrate-create name=init"; \
		exit 1; \
	fi;


	docker compose run --rm migrate \
		create \
		-ext sql \
		-dir /migrations \
		-seq "$(name)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример: make migrate-action action=up 1"; \
		exit 1; \
	fi;

	@docker compose run --rm migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@postgres:5432/${POSTGRES_DB}?sslmode=disable \
		$(action)

# start application
cue-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=127.0.0.1 && \
	go mod tidy && \
	go run cmd/cue/main.go 