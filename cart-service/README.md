# Cart Service

Fast shopping cart service using Node.js and Redis.

## Features

- Add/remove items from cart
- Update quantities
- Calculate totals
- 24-hour TTL on carts

## Environment Variables

- `PORT` - Server port (default: 8080)
- `REDIS_URL` - Redis connection string

## Endpoints

- `GET /cart/:userId` - Get user's cart
- `POST /cart/:userId/items` - Add item to cart
- `PUT /cart/:userId/items/:itemId` - Update item quantity
- `DELETE /cart/:userId/items/:itemId` - Remove item
- `DELETE /cart/:userId` - Clear cart
- `GET /health` - Health check

