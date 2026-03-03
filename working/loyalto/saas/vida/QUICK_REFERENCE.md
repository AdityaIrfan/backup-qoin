# VIDA Identity Platform - Quick Reference

## All Features Overview

| Feature | Endpoint | Queue | Description |
|---------|----------|-------|-------------|
| **Document Verification** | `POST /api/v1/document/verify` | `vida.document.verification` | Verify identity documents (KTP, Passport) |
| **OCR Extraction** | `POST /api/v1/ocr/extract` | `vida.ocr.extraction` | Extract data from documents using OCR |
| **Liveness Detection** | `POST /api/v1/liveness/detect` | `vida.liveness.detection` | Detect if person is live in video/photo |
| **Face Match** | `POST /api/v1/face/match` | `vida.face.match` | Match faces between two images |
| **Demographic Verification** | `POST /api/v1/demographic/verify` | `vida.demographic.verification` | Verify demographic data with gov databases |
| **Digital Signature** | `POST /api/v1/signature/create` | `vida.digital.signature` | Create legally binding digital signatures |
| **Digital Certificate** | `POST /api/v1/certificate/issue` | `vida.digital.certificate` | Issue PSrE-compliant digital certificates |
| **Income Verification** | `POST /api/v1/income/verify` | `vida.income.verification` | Verify income data from documents |

## Standard Flow Pattern

```
1. Client Request
   ↓
2. API Handler (validates, generates request_id)
   ↓
3. RabbitMQ Queue (async message)
   ↓
4. Worker (consumes message)
   ↓
5. VIDA API Client (HTTP request)
   ↓
6. VIDA Platform (processes)
   ↓
7. Response (worker logs, optionally stores)
   ↓
8. Webhook (async callback from VIDA)
```

## Request Format (All Features)

```json
{
  "request_id": "uuid",      // Auto-generated if not provided
  "user_id": "user123",      // Required
  "...": "...",              // Feature-specific fields
  "created_at": "timestamp"  // Auto-added if not provided
}
```

## Response Format (All Features)

```json
{
  "request_id": "uuid",
  "status": "queued|processing|completed|failed",
  "message": "Request has been queued"
}
```

## Webhook Events

| Event Type | Description |
|------------|-------------|
| `document.verification.completed` | Document verification finished |
| `ocr.extraction.completed` | OCR extraction finished |
| `liveness.detection.completed` | Liveness detection finished |
| `face.match.completed` | Face matching finished |
| `demographic.verification.completed` | Demographic verification finished |
| `digital.signature.completed` | Digital signature created |
| `digital.certificate.issued` | Digital certificate issued |
| `income.verification.completed` | Income verification finished |

## Webhook Format

```json
{
  "event_type": "document.verification.completed",
  "request_id": "uuid",
  "status": "completed",
  "data": { ... },
  "timestamp": "2024-01-01T10:00:00Z"
}
```

## Common Use Cases

### 1. User Onboarding
```
Document Verification → OCR Extraction → Liveness Detection → 
Face Match → Demographic Verification → Digital Certificate
```

### 2. Document Signing
```
Digital Certificate (if not exists) → Digital Signature
```

### 3. Financial Verification
```
Income Verification → (Optional) Document Verification
```

## RabbitMQ Queues

All queues are:
- **Durable**: Survive broker restarts
- **Non-exclusive**: Multiple consumers allowed
- **Non-auto-delete**: Persist when unused

## Error Handling

- **Temporary errors**: Message requeued automatically
- **Permanent errors**: Message goes to dead letter queue
- **All errors**: Logged for monitoring

## Health Check

```bash
GET /health
```

Returns:
```json
{
  "status": "healthy",
  "service": "VIDA Identity Platform Integration",
  "time": 1234567890
}
```

## Status Check

```bash
GET /api/v1/status/:request_id
```

Returns current status of a request.

