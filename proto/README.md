# Shared Protocol Buffers

This directory contains shared `.proto` files used across microservices for gRPC communication.

## Services

- `product.proto` - Product catalog service
- `pricing.proto` - Pricing and discount calculations
- `recommendation.proto` - Product recommendations
- `events.proto` - Event schemas for event-driven communication

## Usage

Generate code for your service:

```bash
# Go
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  proto/*.proto

# Java
protoc --java_out=src/main/java proto/*.proto

# Python
python -m grpc_tools.protoc -I. --python_out=. --grpc_python_out=. proto/*.proto
```

