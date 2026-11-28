.DEFAULT_GOAL := help

.PHONY: help build test vet check up down logs verify

help: ## Показать доступные команды
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "%-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Собрать producer, consumer и verify
	go build ./cmd/producer ./cmd/consumer ./cmd/verify

test: ## Запустить unit- и интеграционные тесты
	go test ./...

vet: ## Проверить код статическим анализатором Go
	go vet ./...

check: test vet ## Запустить локальные проверки

up: ## Поднять весь Docker Compose стенд
	docker compose up -d --build

down: ## Остановить стенд, не удаляя тома с данными
	docker compose down -v

logs: ## Показать логи docker compose
	docker compose logs -f

verify: ## Запустить проверку sink
	docker compose run --rm --no-deps verify
