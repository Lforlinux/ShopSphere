# Pricing Service

Price calculation, taxes, and discount management using Python FastAPI.

## Features

- Price calculation with tax
- Discount code validation
- Caching with Redis
- gRPC support (to be implemented)

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_HOST` - Redis host
- `REDIS_PORT` - Redis port

## Endpoints

- `POST /calculate` - Calculate price with tax
- `POST /discount/apply` - Apply discount code
- `GET /health` - Health check

