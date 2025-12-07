# API Gateway

Single entry point for all microservices with JWT validation and rate limiting.

## Features

- JWT token validation
- Rate limiting (100 req/min per user)
- Request routing to backend services
- Health check endpoint

## Environment Variables

- `PORT` - Server port (default: 8000)
- `AUTH_SERVICE_URL` - Auth service URL
- `REDIS_URL` - Redis connection string
- `JWT_SECRET` - JWT secret key

## Endpoints

- `GET /health` - Health check
- `POST /api/auth/register` - Register user
- `POST /api/auth/login` - Login user
- `GET /api/products/*` - Product endpoints (protected)
- `GET /api/cart/*` - Cart endpoints (protected)
- `GET /api/orders/*` - Order endpoints (protected)

