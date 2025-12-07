# Product Service

Product catalog service with basic search functionality using Java Spring Boot.

## Features

- Product CRUD operations
- Category filtering
- Full-text search
- gRPC service (to be implemented)

## Environment Variables

- `SPRING_DATASOURCE_URL` - PostgreSQL connection string
- `SERVER_PORT` - Server port (default: 8080)

## Endpoints

- `GET /products/{id}` - Get product by ID
- `GET /products` - List products (with pagination and category filter)
- `GET /products/search?q=query` - Search products
- `GET /health` - Health check

