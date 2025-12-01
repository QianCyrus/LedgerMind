.PHONY: help build run stop clean test

help:
	@echo "LedgerMind - Makefile Commands"
	@echo "=============================="
	@echo "make build      - Build all Docker images"
	@echo "make run        - Start all services"
	@echo "make stop       - Stop all services"
	@echo "make clean      - Remove all containers and volumes"
	@echo "make test       - Run tests"
	@echo "make logs       - Show logs from all services"

build:
	docker-compose build

run:
	docker-compose up -d
	@echo "Services are starting..."
	@echo "Ledger Core: http://localhost:8080"
	@echo "AI Engine: http://localhost:8000"
	@echo "Web Frontend: http://localhost:3000"

stop:
	docker-compose down

clean:
	docker-compose down -v
	@echo "All containers and volumes removed"

logs:
	docker-compose logs -f

test:
	@echo "Running tests..."
	cd services/ledger-core && go test ./...
	cd services/ai-engine && python -m pytest

dev-ledger:
	cd services/ledger-core && go run cmd/main.go

dev-ai:
	cd services/ai-engine && uvicorn app.main:app --reload --port 8000

dev-web:
	cd services/web-frontend && npm run dev
