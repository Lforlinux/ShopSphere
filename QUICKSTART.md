# Quick Start Guide

## Prerequisites

- Docker Desktop (or Docker Engine + Docker Compose)
- 8GB+ RAM recommended
- Ports 3000, 5432, 6379, 8000, 8081-8090, 18081-18082, 19092, 19644 available

## First Time Setup

1. **Clone and navigate to the project:**
   ```bash
   cd ShopSphere
   ```

2. **Start all services:**
   ```bash
   docker compose up --build
   ```
   
   This will:
   - Build Docker images for all 12 services
   - Start PostgreSQL, Redis, and Redpanda
   - Start all microservices
   - Start the frontend

3. **Wait for services to be healthy** (about 1-2 minutes):
   ```bash
   # Check service health
   make test
   
   # Or manually check
   curl http://localhost:8000/health
   ```

4. **Access the application:**
   - Frontend: http://localhost:3000
   - API Gateway: http://localhost:8000

## Common Commands

```bash
# Start services in background
make up
# or
docker compose up -d

# View logs
make logs
# or
docker compose logs -f [service-name]

# Stop services
make down
# or
docker compose down

# Rebuild everything
make rebuild

# Clean everything (removes volumes)
make clean
```

## Testing the Services

### 1. Register a User
```bash
curl -X POST http://localhost:8000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

Save the `token` from the response.

### 3. Get Products
```bash
curl http://localhost:8000/api/products \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### 4. Add to Cart
```bash
curl -X POST http://localhost:8000/api/cart/USER_ID/items \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "productId": "product-1",
    "quantity": 2,
    "price": 99.99
  }'
```

## Troubleshooting

### Services won't start
- Check if ports are already in use: `lsof -i :8000`
- Check Docker resources (CPU/Memory)
- View logs: `docker compose logs [service-name]`

### Database connection errors
- Wait for PostgreSQL to be fully ready (check health)
- Verify DATABASE_URL environment variables

### Frontend not loading
- Check if API Gateway is running: `curl http://localhost:8000/health`
- Check browser console for CORS errors
- Verify NEXT_PUBLIC_API_GATEWAY_URL

## Next Steps

- Add sample products to the database
- Implement gRPC endpoints
- Add WebSocket support for real-time updates
- Set up monitoring (Prometheus, Grafana)
- Add distributed tracing (Jaeger, Zipkin)

