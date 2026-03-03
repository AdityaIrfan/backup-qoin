# VIDA Identity Platform - Feature Flows

This document describes the complete flow for all VIDA Identity Platform features.

## Architecture Overview

```
┌─────────────┐         ┌──────────────┐         ┌──────────────┐         ┌─────────────┐
│   Client    │────────▶│   REST API   │────────▶│   RabbitMQ   │────────▶│   Worker   │
│ Application │         │   (Gin)      │         │   Queue      │         │  Process   │
└─────────────┘         └──────────────┘         └──────────────┘         └─────────────┘
                                                                                    │
                                                                                    ▼
                                                                          ┌──────────────┐
                                                                          │  VIDA API    │
                                                                          │   Client     │
                                                                          └──────────────┘
                                                                                    │
                                                                                    ▼
                                                                          ┌──────────────┐
                                                                          │  VIDA Cloud  │
                                                                          │   Platform   │
                                                                          └──────────────┘
                                                                                    │
                                                                                    ▼
                                                                          ┌──────────────┐
                                                                          │   Webhook    │
                                                                          │   Handler    │
                                                                          └──────────────┘
```

## General Request Flow

```
1. Client Application
   │
   ├─▶ POST /api/v1/{feature}
   │   └─ Request Body (JSON)
   │
2. API Handler
   │
   ├─▶ Validates Request
   ├─▶ Generates Request ID (UUID)
   ├─▶ Adds Timestamp
   │
3. RabbitMQ Publisher
   │
   ├─▶ Serializes Request to JSON
   ├─▶ Publishes to Queue: vida.{feature}.{action}
   │
4. Worker Consumer
   │
   ├─▶ Receives Message from Queue
   ├─▶ Deserializes JSON to Request Model
   │
5. VIDA API Client
   │
   ├─▶ Prepares HTTP Request
   ├─▶ Adds Authentication Headers
   ├─▶ Sends to VIDA API Endpoint
   │
6. VIDA Platform
   │
   ├─▶ Processes Request
   ├─▶ Returns Response
   │
7. Worker Processing
   │
   ├─▶ Receives VIDA Response
   ├─▶ Processes Result
   ├─▶ (Optional) Publishes to Response Queue
   ├─▶ (Optional) Saves to Database
   │
8. Webhook (Async)
   │
   ├─▶ VIDA Platform sends Webhook
   ├─▶ Webhook Handler receives
   ├─▶ Verifies Signature
   ├─▶ Processes Event
```

---

## Feature 1: Document Verification Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/document/verify
{
  "user_id": "user123",
  "document_type": "KTP",
  "document_image": "base64_encoded_image"
}
    │
    ▼
API Handler (DocumentVerification)
    │
    ├─ Generates request_id (UUID)
    ├─ Adds created_at timestamp
    │
    ▼
RabbitMQ Queue: "vida.document.verification"
    │
    ▼
Worker: handleDocumentVerification
    │
    ├─ Deserializes request
    ├─ Logs: "Processing document verification request: {request_id}"
    │
    ▼
VIDA API Client: DocumentVerification()
    │
    ├─ POST https://api.vida.id/api/v1/document/verify
    ├─ Headers:
    │   ├─ Authorization: Bearer {API_KEY}
    │   ├─ X-API-Secret: {API_SECRET}
    │   └─ Content-Type: application/json
    │
    ▼
VIDA Platform
    │
    ├─ Validates document
    ├─ Extracts information
    ├─ Verifies authenticity
    │
    ▼
Response: DocumentVerificationResponse
{
  "request_id": "uuid",
  "status": "verified",
  "verified": true,
  "confidence": 0.95,
  "details": "Document verified successfully",
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Document verification completed: {request_id} - Status: {status}"
    ├─ (Optional) Publishes to response queue
    ├─ (Optional) Updates database
    │
    ▼
Acknowledges RabbitMQ Message
```

### Webhook Flow (Async)
```
VIDA Platform
    │
    ▼
POST /webhooks/vida
{
  "event_type": "document.verification.completed",
  "request_id": "uuid",
  "status": "verified",
  "data": { ... },
  "timestamp": "2024-01-01T10:00:00Z"
}
    │
    ▼
Webhook Handler: VIDAWebhookHandler
    │
    ├─ Reads request body
    ├─ Verifies signature (if configured)
    ├─ Parses webhook JSON
    │
    ▼
Event Router
    │
    ├─ Switch on event_type
    │   └─ "document.verification.completed"
    │
    ▼
handleDocumentVerificationWebhook
    │
    ├─ Updates database with final status
    ├─ Notifies other services
    ├─ Triggers follow-up actions
    │
    ▼
Response: 200 OK
```

---

## Feature 2: OCR Data Extraction Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/ocr/extract
{
  "user_id": "user123",
  "document_type": "KTP",
  "document_image": "base64_encoded_image"
}
    │
    ▼
API Handler (OCRDataExtraction)
    │
    ├─ Generates request_id
    ├─ Adds timestamp
    │
    ▼
RabbitMQ Queue: "vida.ocr.extraction"
    │
    ▼
Worker: handleOCRExtraction
    │
    ├─ Deserializes request
    ├─ Logs: "Processing OCR extraction request: {request_id}"
    │
    ▼
VIDA API Client: OCRDataExtraction()
    │
    ├─ POST https://api.vida.id/api/v1/ocr/extract
    │
    ▼
VIDA Platform
    │
    ├─ Performs OCR on document
    ├─ Extracts structured data
    │
    ▼
Response: OCRDataExtractionResponse
{
  "request_id": "uuid",
  "status": "completed",
  "extracted_data": {
    "name": "John Doe",
    "nik": "1234567890123456",
    "date_of_birth": "1990-01-01",
    "address": "123 Main St"
  },
  "confidence": 0.92,
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "OCR extraction completed: {request_id} - Status: {status}"
    ├─ Stores extracted data
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "ocr.extraction.completed",
  "request_id": "uuid",
  "status": "completed",
  "data": {
    "extracted_data": { ... }
  }
}
    │
    ▼
handleOCRExtractionWebhook
    │
    ├─ Updates database with extracted data
    ├─ Triggers data processing
```

---

## Feature 3: Liveness Detection Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/liveness/detect
{
  "user_id": "user123",
  "video_base64": "base64_encoded_video"
  // OR
  "video_url": "https://example.com/video.mp4"
}
    │
    ▼
API Handler (LivenessDetection)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.liveness.detection"
    │
    ▼
Worker: handleLivenessDetection
    │
    ├─ Logs: "Processing liveness detection request: {request_id}"
    │
    ▼
VIDA API Client: LivenessDetection()
    │
    ├─ POST https://api.vida.id/api/v1/liveness/detect
    │
    ▼
VIDA Platform
    │
    ├─ Analyzes video for liveness
    ├─ Detects face movements
    ├─ Verifies person is alive (not a photo/recording)
    │
    ▼
Response: LivenessDetectionResponse
{
  "request_id": "uuid",
  "status": "completed",
  "is_live": true,
  "confidence": 0.98,
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Liveness detection completed: {request_id} - IsLive: {is_live}"
    ├─ Stores result
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "liveness.detection.completed",
  "request_id": "uuid",
  "status": "completed",
  "data": {
    "is_live": true,
    "confidence": 0.98
  }
}
    │
    ▼
handleLivenessDetectionWebhook
    │
    ├─ Updates verification status
```

---

## Feature 4: Face Match Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/face/match
{
  "user_id": "user123",
  "reference_image": "base64_encoded_image",
  "compare_image": "base64_encoded_image"
}
    │
    ▼
API Handler (FaceMatch)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.face.match"
    │
    ▼
Worker: handleFaceMatch
    │
    ├─ Logs: "Processing face match request: {request_id}"
    │
    ▼
VIDA API Client: FaceMatch()
    │
    ├─ POST https://api.vida.id/api/v1/face/match
    │
    ▼
VIDA Platform
    │
    ├─ Extracts facial features from both images
    ├─ Compares facial features
    ├─ Calculates similarity score
    │
    ▼
Response: FaceMatchResponse
{
  "request_id": "uuid",
  "status": "completed",
  "match": true,
  "confidence": 0.95,
  "similarity": 0.97,
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Face match completed: {request_id} - Match: {match}, Similarity: {similarity}"
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "face.match.completed",
  "request_id": "uuid",
  "status": "completed",
  "data": {
    "match": true,
    "similarity": 0.97
  }
}
    │
    ▼
handleFaceMatchWebhook
    │
    ├─ Updates biometric verification status
```

---

## Feature 5: Demographic Verification Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/demographic/verify
{
  "user_id": "user123",
  "nik": "1234567890123456",
  "full_name": "John Doe",
  "date_of_birth": "1990-01-01",
  "place_of_birth": "Jakarta"
}
    │
    ▼
API Handler (DemographicVerification)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.demographic.verification"
    │
    ▼
Worker: handleDemographicVerification
    │
    ├─ Logs: "Processing demographic verification request: {request_id}"
    │
    ▼
VIDA API Client: DemographicVerification()
    │
    ├─ POST https://api.vida.id/api/v1/demographic/verify
    │
    ▼
VIDA Platform
    │
    ├─ Queries authoritative sources (government databases)
    ├─ Compares provided data with official records
    ├─ Verifies demographic information
    │
    ▼
Response: DemographicVerificationResponse
{
  "request_id": "uuid",
  "status": "verified",
  "verified": true,
  "data": {
    "nik": "1234567890123456",
    "name_match": true,
    "dob_match": true,
    "pob_match": true
  },
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Demographic verification completed: {request_id} - Verified: {verified}"
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "demographic.verification.completed",
  "request_id": "uuid",
  "status": "verified",
  "data": {
    "verified": true,
    "verification_details": { ... }
  }
}
    │
    ▼
handleDemographicVerificationWebhook
    │
    ├─ Updates user verification status
```

---

## Feature 6: Digital Signature Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/signature/create
{
  "user_id": "user123",
  "document_hash": "sha256_hash_of_document",
  "document_type": "PDF"
}
    │
    ▼
API Handler (DigitalSignature)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.digital.signature"
    │
    ▼
Worker: handleDigitalSignature
    │
    ├─ Logs: "Processing digital signature request: {request_id}"
    │
    ▼
VIDA API Client: DigitalSignature()
    │
    ├─ POST https://api.vida.id/api/v1/signature/create
    │
    ▼
VIDA Platform
    │
    ├─ Validates user has digital certificate
    ├─ Creates digital signature
    ├─ Attaches signature to document
    │
    ▼
Response: DigitalSignatureResponse
{
  "request_id": "uuid",
  "status": "completed",
  "signature_hash": "signature_hash",
  "signed_doc_url": "https://api.vida.id/signed/{signature_id}",
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Digital signature completed: {request_id} - Status: {status}"
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "digital.signature.completed",
  "request_id": "uuid",
  "status": "completed",
  "data": {
    "signature_hash": "...",
    "signed_doc_url": "..."
  }
}
    │
    ▼
handleDigitalSignatureWebhook
    │
    ├─ Stores signed document URL
    ├─ Updates document status
```

---

## Feature 7: Digital Certificate Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/certificate/issue
{
  "user_id": "user123"
}
    │
    ▼
API Handler (DigitalCertificate)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.digital.certificate"
    │
    ▼
Worker: handleDigitalCertificate
    │
    ├─ Logs: "Processing digital certificate request: {request_id}"
    │
    ▼
VIDA API Client: DigitalCertificate()
    │
    ├─ POST https://api.vida.id/api/v1/certificate/issue
    │
    ▼
VIDA Platform
    │
    ├─ Validates user identity (must have completed verification)
    ├─ Issues digital certificate (PSrE compliant)
    ├─ Generates certificate ID
    │
    ▼
Response: DigitalCertificateResponse
{
  "request_id": "uuid",
  "status": "issued",
  "certificate_id": "cert_123456",
  "certificate_url": "https://api.vida.id/certificate/{certificate_id}",
  "expires_at": "2025-01-01T00:00:00Z",
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Digital certificate completed: {request_id} - Certificate ID: {certificate_id}"
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "digital.certificate.issued",
  "request_id": "uuid",
  "status": "issued",
  "data": {
    "certificate_id": "cert_123456",
    "certificate_url": "...",
    "expires_at": "..."
  }
}
    │
    ▼
handleDigitalCertificateWebhook
    │
    ├─ Stores certificate information
    ├─ Updates user certificate status
```

---

## Feature 8: Income Verification Flow

### Request Flow
```
Client App
    │
    ▼
POST /api/v1/income/verify
{
  "user_id": "user123",
  "document_type": "Payslip",
  "document_image": "base64_encoded_image"
}
    │
    ▼
API Handler (IncomeVerification)
    │
    ├─ Generates request_id
    │
    ▼
RabbitMQ Queue: "vida.income.verification"
    │
    ▼
Worker: handleIncomeVerification
    │
    ├─ Logs: "Processing income verification request: {request_id}"
    │
    ▼
VIDA API Client: IncomeVerification()
    │
    ├─ POST https://api.vida.id/api/v1/income/verify
    │
    ▼
VIDA Platform
    │
    ├─ Performs OCR on income document
    ├─ Extracts income data using AI
    ├─ Verifies income information
    │
    ▼
Response: IncomeVerificationResponse
{
  "request_id": "uuid",
  "status": "verified",
  "verified": true,
  "income_data": {
    "monthly_income": 5000000,
    "currency": "IDR",
    "period": "2024-01",
    "employer": "Company Name"
  },
  "confidence": 0.93,
  "processed_at": "2024-01-01T10:00:00Z"
}
    │
    ▼
Worker Processing
    │
    ├─ Logs: "Income verification completed: {request_id} - Verified: {verified}"
    │
    ▼
Acknowledges Message
```

### Webhook Flow
```
VIDA Platform → POST /webhooks/vida
{
  "event_type": "income.verification.completed",
  "request_id": "uuid",
  "status": "verified",
  "data": {
    "verified": true,
    "income_data": { ... }
  }
}
    │
    ▼
handleIncomeVerificationWebhook
    │
    ├─ Stores income data
    ├─ Updates user financial profile
```

---

## Complete Integration Flow Example

### Scenario: User Onboarding with Full Verification

```
Step 1: Document Verification
Client → POST /api/v1/document/verify
  → Queue: vida.document.verification
  → Worker processes
  → VIDA API verifies KTP
  → Response: Document verified ✓

Step 2: OCR Data Extraction
Client → POST /api/v1/ocr/extract
  → Queue: vida.ocr.extraction
  → Worker processes
  → VIDA API extracts data from KTP
  → Response: Extracted data (NIK, Name, DOB, etc.)

Step 3: Liveness Detection
Client → POST /api/v1/liveness/detect
  → Queue: vida.liveness.detection
  → Worker processes
  → VIDA API verifies person is live
  → Response: Liveness confirmed ✓

Step 4: Face Match
Client → POST /api/v1/face/match
  → Queue: vida.face.match
  → Worker processes
  → VIDA API compares face from KTP with selfie
  → Response: Face matched ✓

Step 5: Demographic Verification
Client → POST /api/v1/demographic/verify
  → Queue: vida.demographic.verification
  → Worker processes
  → VIDA API verifies with government database
  → Response: Demographic verified ✓

Step 6: Digital Certificate (if all verifications pass)
Client → POST /api/v1/certificate/issue
  → Queue: vida.digital.certificate
  → Worker processes
  → VIDA API issues digital certificate
  → Response: Certificate issued ✓

Step 7: Digital Signature (now user can sign documents)
Client → POST /api/v1/signature/create
  → Queue: vida.digital.signature
  → Worker processes
  → VIDA API creates digital signature
  → Response: Document signed ✓
```

---

## RabbitMQ Queue Architecture

```
┌─────────────────────────────────────────────────┐
│            RabbitMQ Message Broker              │
├─────────────────────────────────────────────────┤
│                                                 │
│  Exchange: (default)                            │
│                                                 │
│  Queues:                                       │
│  ├─ vida.document.verification (durable)       │
│  ├─ vida.ocr.extraction (durable)              │
│  ├─ vida.liveness.detection (durable)          │
│  ├─ vida.face.match (durable)                   │
│  ├─ vida.demographic.verification (durable)    │
│  ├─ vida.digital.signature (durable)           │
│  ├─ vida.digital.certificate (durable)         │
│  └─ vida.income.verification (durable)         │
│                                                 │
│  Message Properties:                            │
│  ├─ ContentType: application/json              │
│  ├─ DeliveryMode: Persistent                   │
│  └─ Timestamp: auto-added                      │
│                                                 │
└─────────────────────────────────────────────────┘
```

## Error Handling Flow

```
Request Processing
    │
    ├─▶ Success Path
    │   └─ Worker processes → Acknowledges → Message removed
    │
    └─▶ Error Path
        │
        ├─▶ Processing Error
        │   ├─ Logs error
        │   ├─ Nacks message (requeue=true)
        │   └─ Message goes back to queue for retry
        │
        ├─▶ VIDA API Error
        │   ├─ Logs error
        │   ├─ Nacks message (requeue=true)
        │   └─ Retry with exponential backoff
        │
        └─▶ Permanent Error
            ├─ Logs error
            ├─ Nacks message (requeue=false)
            └─ Message goes to dead letter queue
```

## Status Check Flow

```
Client App
    │
    ▼
GET /api/v1/status/:request_id
    │
    ▼
API Handler (CheckStatus)
    │
    ├─ Retrieves request_id from URL
    │
    ▼
(Implementation needed)
    │
    ├─ Option 1: Query Database
    │   └─ Returns stored status
    │
    ├─ Option 2: Query VIDA API
    │   └─ VIDA API Client: CheckStatus(request_id)
    │
    ▼
Response
{
  "request_id": "uuid",
  "status": "processing|completed|failed",
  "details": { ... }
}
```

---

## Summary

All features follow the same architectural pattern:

1. **Client Request** → REST API endpoint
2. **API Handler** → Validates and queues request
3. **RabbitMQ** → Asynchronous message queue
4. **Worker** → Processes message and calls VIDA API
5. **VIDA Platform** → Performs verification/processing
6. **Worker** → Handles response and logs
7. **Webhook** → Async callback from VIDA Platform (optional)

This architecture provides:
- ✅ **Scalability**: Multiple workers can process messages
- ✅ **Reliability**: Messages are persisted and retried on failure
- ✅ **Decoupling**: API and processing are separated
- ✅ **Flexibility**: Easy to add new features
- ✅ **Monitoring**: All operations are logged

