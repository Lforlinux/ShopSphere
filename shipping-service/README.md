# Shipping Service

Shipping calculation and booking service.

## Features

- Shipping cost calculation
- Carrier selection
- Tracking number generation
- Event publishing

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `KAFKA_BROKERS` - Kafka/Redpanda broker addresses

## Endpoints

- `POST /shipping/calculate` - Calculate shipping cost
- `POST /shipping/book` - Book shipping
- `GET /shipping/:order_id` - Get shipping details
- `GET /health` - Health check

