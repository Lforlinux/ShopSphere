# Docker Troubleshooting

## Current Issue: Overlay2 Filesystem Error

**Error:** `Error response from daemon: readlink /var/lib/docker/overlay2: invalid argument`

This is a known issue with Docker Desktop on macOS, typically caused by:
1. Corrupted Docker state
2. Filesystem issues
3. Docker Desktop needing a restart

## Solutions (try in order)

### 1. Restart Docker Desktop
- Quit Docker Desktop completely
- Restart Docker Desktop
- Wait for it to fully start
- Try `make up` again

### 2. Reset Docker to Factory Defaults
**Warning:** This will remove all containers, images, and volumes!

1. Open Docker Desktop
2. Go to Settings → Troubleshoot
3. Click "Reset to factory defaults"
4. Restart Docker Desktop
5. Try `make up` again

### 3. Clean Docker System
```bash
# Remove all stopped containers, unused networks, and dangling images
docker system prune -a --volumes

# Then restart Docker Desktop
```

### 4. Manual Docker Compose (if Docker works but compose has issues)
```bash
# Try building services individually
docker compose build api-gateway
docker compose build auth-service
# ... etc

# Then start
docker compose up -d
```

### 5. Alternative: Use Docker Compose V1
If you have `docker-compose` (v1) installed:
```bash
docker-compose up -d --build
```

## Verify Docker is Working

```bash
# Check Docker is running
docker ps

# Check Docker info
docker info

# Test with a simple container
docker run hello-world
```

## If Nothing Works

1. **Update Docker Desktop** to the latest version
2. **Check system requirements** - Ensure you have enough disk space
3. **Check Docker Desktop logs** - View → Logs in Docker Desktop
4. **Reinstall Docker Desktop** as a last resort

## Alternative: Build Services Locally

If Docker continues to have issues, you can run services locally:

```bash
# Go services (need Go installed)
cd api-gateway && go run main.go

# Node.js services (need Node.js installed)
cd cart-service && npm install && npm start

# Python services (need Python installed)
cd pricing-service && pip install -r requirements.txt && python main.py

# Java service (need Maven and Java installed)
cd product-service && mvn spring-boot:run
```

Note: You'll need to configure each service's environment variables and ensure PostgreSQL, Redis, and Redpanda are running separately.

