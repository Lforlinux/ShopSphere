.PHONY: help build up down logs clean test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all Docker images
	docker compose build

up: ## Start all services
	docker compose up -d

down: ## Stop all services
	docker compose down

logs: ## Show logs from all services
	docker compose logs -f

clean: ## Remove all containers, volumes, and images
	docker compose down -v --rmi all

test: ## Run health checks on all services
	@echo "Testing services..."
	@curl -s http://localhost:8000/health || echo "API Gateway: FAILED"
	@curl -s http://localhost:8081/health || echo "Auth Service: FAILED"
	@curl -s http://localhost:8082/health || echo "Product Service: FAILED"
	@curl -s http://localhost:8083/health || echo "Inventory Service: FAILED"
	@curl -s http://localhost:8084/health || echo "Pricing Service: FAILED"
	@curl -s http://localhost:8085/health || echo "Cart Service: FAILED"
	@curl -s http://localhost:8086/health || echo "Order Service: FAILED"
	@curl -s http://localhost:8087/health || echo "Payment Service: FAILED"
	@curl -s http://localhost:8088/health || echo "Shipping Service: FAILED"
	@curl -s http://localhost:8089/health || echo "Notification Service: FAILED"
	@curl -s http://localhost:8090/health || echo "Recommendation Service: FAILED"

restart: down up ## Restart all services

rebuild: clean build up ## Clean, rebuild, and start all services

