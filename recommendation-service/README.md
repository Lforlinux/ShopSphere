# Recommendation Service

Product recommendation service using collaborative filtering and Faiss.

## Features

- Collaborative filtering
- Product embeddings (Faiss)
- User interaction tracking
- Cold start handling

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_HOST` - Redis host
- `REDIS_PORT` - Redis port

## Endpoints

- `POST /recommendations` - Get product recommendations
- `POST /interactions` - Record user interaction
- `GET /health` - Health check

