# Notification Service

Fire-and-forget notification service for email, SMS, and push notifications.

## Features

- Email notifications
- SMS notifications
- Push notifications
- Event-driven (consumes from Kafka)

## Environment Variables

- `PORT` - Server port (default: 8080)
- `KAFKA_BROKERS` - Kafka/Redpanda broker addresses

## Endpoints

- `GET /health` - Health check

## Event Types

- `order.created` - Send order confirmation email
- `order.completed` - Send shipping notification
- `payment.failed` - Send payment failure notification

