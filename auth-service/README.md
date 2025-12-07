# Auth Service

Handles user authentication with JWT and refresh tokens.

## Features

- User registration
- User login
- JWT access tokens (15 min expiry)
- Refresh tokens (7 days, stored in Redis)
- Password hashing with bcrypt

## Environment Variables

- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_URL` - Redis connection string
- `JWT_SECRET` - JWT signing secret

## Endpoints

- `POST /register` - Register new user
- `POST /login` - Login user
- `POST /refresh` - Refresh access token
- `GET /health` - Health check

