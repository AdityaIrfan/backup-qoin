# VIDA Identity Platform Integration

A comprehensive Go-based integration for the VIDA Identity Platform using RabbitMQ for asynchronous message processing.

## Features

This integration implements all VIDA Identity Platform features:

1. **Document Verification** - Verify identity documents (KTP, Passport, etc.)
2. **OCR Data Extraction** - Extract data from documents using OCR
3. **Liveness Detection** - Detect if a person is live in video/photo
4. **Face Match and Demographic Verification** - Match faces and verify demographic data
5. **Digital Signature** - Create legally binding digital signatures
6. **Digital Certificate** - Issue digital certificates
7. **Income Verification** - Verify income data from documents

## Documentation

- **[FLOWS.md](./FLOWS.md)** - Detailed flow documentation for all features
- **[FLOW_DIAGRAMS.md](./FLOW_DIAGRAMS.md)** - Visual flow diagrams
- **[QUICK_REFERENCE.md](./QUICK_REFERENCE.md)** - Quick reference guide
- **[REAL_WORLD_USE_CASES.md](./REAL_WORLD_USE_CASES.md)** - Real-world use cases and business scenarios
- **[BUSINESS_SCENARIOS.md](./BUSINESS_SCENARIOS.md)** - Business problems VIDA solves
- **[WEBHOOKS_EXPLAINED.md](./WEBHOOKS_EXPLAINED.md)** - How webhooks work and when they're triggered
- **[WEBHOOK_VS_SYNC.md](./WEBHOOK_VS_SYNC.md)** - Synchronous vs Webhook approach comparison
- **[WEBHOOK_ARCHITECTURE.md](./WEBHOOK_ARCHITECTURE.md)** - Should all processes use webhooks?
- **[LIVENESS_DETECTION_EXPLAINED.md](./LIVENESS_DETECTION_EXPLAINED.md)** - How liveness detection works, WebSocket vs REST API
- **[LIVENESS_WEBSOCKET_EXAMPLE.md](./LIVENESS_WEBSOCKET_EXAMPLE.md)** - WebSocket implementation example (optional)

## Architecture

The system uses an event-driven architecture with RabbitMQ:

- **API Layer**: REST API endpoints using Gin framework
- **Message Queue**: RabbitMQ for asynchronous processing
- **Workers**: Background workers that process VIDA API requests
- **Webhooks**: Handlers for VIDA platform callbacks

## Prerequisites

- Go 1.21 or higher
- RabbitMQ (can be run via Docker)
- VIDA API credentials

## Setup

1. **Clone and install dependencies:**
   ```bash
   go mod download
   ```

2. **Configure environment variables:**
   ```bash
   cp .env.example .env
   # Edit .env with your VIDA API credentials
   ```

3. **Start RabbitMQ (using Docker):**
   ```bash
   docker-compose up -d rabbitmq
   ```

4. **Run the application:**
   ```bash
   make run
   # or
   go run ./main.go
   ```

## Docker Setup

Run everything with Docker Compose:

```bash
docker-compose up -d
```

This will start:
- RabbitMQ on port 5672 (management UI on 15672)
- VIDA API service on port 8080

## API Endpoints

### Health Check
```
GET /health
```

### Document Verification
```
POST /api/v1/document/verify
Content-Type: application/json

{
  "user_id": "user123",
  "document_type": "KTP",
  "document_image": "base64_encoded_image"
}
```

### OCR Data Extraction
```
POST /api/v1/ocr/extract
Content-Type: application/json

{
  "user_id": "user123",
  "document_type": "KTP",
  "document_image": "base64_encoded_image"
}
```

### Liveness Detection
```
POST /api/v1/liveness/detect
Content-Type: application/json

{
  "user_id": "user123",
  "video_base64": "base64_encoded_video"
}
```

### Face Match
```
POST /api/v1/face/match
Content-Type: application/json

{
  "user_id": "user123",
  "reference_image": "base64_encoded_image",
  "compare_image": "base64_encoded_image"
}
```

### Demographic Verification
```
POST /api/v1/demographic/verify
Content-Type: application/json

{
  "user_id": "user123",
  "nik": "1234567890123456",
  "full_name": "John Doe",
  "date_of_birth": "1990-01-01"
}
```

### Digital Signature
```
POST /api/v1/signature/create
Content-Type: application/json

{
  "user_id": "user123",
  "document_hash": "sha256_hash",
  "document_type": "PDF"
}
```

### Digital Certificate
```
POST /api/v1/certificate/issue
Content-Type: application/json

{
  "user_id": "user123"
}
```

### Income Verification
```
POST /api/v1/income/verify
Content-Type: application/json

{
  "user_id": "user123",
  "document_type": "Payslip",
  "document_image": "base64_encoded_image"
}
```

### Check Status
```
GET /api/v1/status/:request_id
```

### Webhooks
```
POST /webhooks/vida
```

## RabbitMQ Queues

The following queues are used for processing:

- `vida.document.verification`
- `vida.ocr.extraction`
- `vida.liveness.detection`
- `vida.face.match`
- `vida.demographic.verification`
- `vida.digital.signature`
- `vida.digital.certificate`
- `vida.income.verification`

## Project Structure

```
vida/
├── api/              # API handlers and routes
│   ├── handlers.go   # Request handlers
│   ├── routes.go     # Route definitions
│   └── webhooks.go   # Webhook handlers
├── config/           # Configuration management
│   └── config.go
├── models/           # Data models
│   └── models.go
├── rabbitmq/         # RabbitMQ connection and utilities
│   └── connection.go
├── vida/             # VIDA API client
│   └── client.go
├── workers/           # Background workers
│   └── workers.go
├── main.go           # Application entry point
├── go.mod            # Go dependencies
├── Dockerfile        # Docker configuration
├── docker-compose.yml
└── Makefile          # Build commands
```

## Environment Variables

See `.env.example` for all available configuration options:

- `VIDA_API_BASE_URL` - VIDA API base URL
- `VIDA_API_KEY` - VIDA API key
- `VIDA_API_SECRET` - VIDA API secret
- `RABBITMQ_HOST` - RabbitMQ host
- `RABBITMQ_PORT` - RabbitMQ port
- `RABBITMQ_USER` - RabbitMQ username
- `RABBITMQ_PASSWORD` - RabbitMQ password
- `PORT` - Application port (default: 8080)

## Development

```bash
# Run with hot reload (requires air or similar)
make run

# Run tests
make test

# Build binary
make build

# Clean build artifacts
make clean
```

## License

MIT

