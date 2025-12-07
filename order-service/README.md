# Order Service

Order management with Saga pattern and transactional outbox.

## Features

- Create orders
- Order status tracking
- Transactional outbox pattern
- Event-driven architecture

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `KAFKA_BROKERS` - Kafka/Redpanda broker addresses

## Endpoints

- `POST /orders` - Create new order
- `GET /orders/:id` - Get order by ID
- `GET /orders/user/:user_id` - Get user's orders
- `GET /health` - Health check

