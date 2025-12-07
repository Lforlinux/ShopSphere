# ShopSphere

A modern, production-ready microservices e-commerce platform built with 12 decoupled services demonstrating best practices for 2025.

## Architecture

ShopSphere consists of 12 microservices:

1. **api-gateway** - Single entry point with JWT validation and rate limiting (Go)
2. **auth-service** - Authentication with JWT and refresh tokens (Go)
3. **product-service** - Product catalog with search (Java Spring Boot)
4. **inventory-service** - Stock management with event-driven updates (Go)
5. **pricing-service** - Price calculation, taxes, discounts (Python FastAPI)
6. **cart-service** - Fast shopping cart (Node.js + Redis)
7. **order-service** - Order management with Saga pattern (Go)
8. **payment-service** - Payment processing with webhooks (Node.js)
9. **shipping-service** - Shipping calculation and booking (Python)
10. **notification-service** - Email/SMS/push notifications (Node.js)
11. **recommendation-service** - Product recommendations (Python + Faiss)
12. **frontend** - Next.js 15 storefront (TypeScript)

## Tech Stack

- **Languages**: Go, Java, Python, Node.js, TypeScript
- **Databases**: PostgreSQL, Redis
- **Message Queue**: Redpanda (Kafka-compatible)
- **Communication**: HTTP, gRPC, Events
- **Frontend**: Next.js 15 (App Router)

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Make (optional, for convenience)

### Run Everything

```bash
# Clone the repository
git clone <your-repo-url>
cd ShopSphere

# Start all services
docker compose up --build

# Or in detached mode
docker compose up -d --build
```

### Access Services

- **Frontend**: http://localhost:3000
- **API Gateway**: http://localhost:8000
- **Individual Services**: 
  - Auth: http://localhost:8081
  - Product: http://localhost:8082
  - Inventory: http://localhost:8083
  - Pricing: http://localhost:8084
  - Cart: http://localhost:8085
  - Order: http://localhost:8086
  - Payment: http://localhost:8087
  - Shipping: http://localhost:8088
  - Notification: http://localhost:8089
  - Recommendation: http://localhost:8090

### Health Checks

```bash
# Check all services
curl http://localhost:8000/health
curl http://localhost:8081/health
# ... etc
```

## Development

### Running Individual Services

Each service can be run independently:

```bash
# Example: Run auth-service
cd auth-service
go mod download
go run main.go
```

### Environment Variables

Each service has its own environment variables. See individual service READMEs for details.

## Project Structure

```
shopsphere/
├── api-gateway/          # API Gateway service
├── auth-service/         # Authentication service
├── product-service/      # Product catalog service
├── inventory-service/    # Inventory management
├── pricing-service/      # Pricing and discounts
├── cart-service/         # Shopping cart
├── order-service/        # Order management
├── payment-service/      # Payment processing
├── shipping-service/     # Shipping management
├── notification-service/ # Notifications
├── recommendation-service/ # Recommendations
├── frontend/            # Next.js frontend
├── infra/               # Infrastructure configs
│   ├── postgres/
│   ├── redis/
│   └── redpanda/
├── proto/               # Shared Protocol Buffers
├── docker-compose.yml   # Local development setup
└── .github/workflows/   # CI/CD pipelines
```

## Features Demonstrated

- ✅ Microservices architecture
- ✅ API Gateway pattern
- ✅ JWT authentication
- ✅ Event-driven architecture
- ✅ Saga pattern for distributed transactions
- ✅ Transactional outbox pattern
- ✅ Rate limiting
- ✅ Caching strategies
- ✅ gRPC communication
- ✅ Multiple programming languages
- ✅ Docker containerization
- ✅ CI/CD with GitHub Actions

## CI/CD

GitHub Actions workflow automatically builds and publishes Docker images for all services on push to main/develop branches.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT

