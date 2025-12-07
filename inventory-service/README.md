# Inventory Service

Manages stock levels and reservations with event-driven architecture.

## Features

- Stock level tracking
- Inventory reservation
- Release reservations
- Event-driven updates via Kafka/Redpanda

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `KAFKA_BROKERS` - Kafka/Redpanda broker addresses

## Endpoints

- `GET /inventory/:product_id` - Get inventory for product
- `POST /inventory/reserve` - Reserve inventory for order
- `POST /inventory/release` - Release reserved inventory
- `GET /health` - Health check

