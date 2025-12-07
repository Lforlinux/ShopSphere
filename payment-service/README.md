# Payment Service

Payment processing with Stripe/PayPal integration and webhooks.

## Features

- Payment processing
- Webhook handling
- Event publishing
- Mock payment gateway

## Environment Variables

- `PORT` - Server port (default: 8080)
- `KAFKA_BROKERS` - Kafka/Redpanda broker addresses

## Endpoints

- `POST /payments` - Process payment
- `POST /webhooks` - Payment webhook handler
- `GET /payments/:paymentId` - Get payment status
- `GET /health` - Health check

