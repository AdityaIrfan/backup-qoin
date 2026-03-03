# VIDA Identity Platform - Flow Diagrams

This document provides visual flow diagrams for each feature.

## 1. Document Verification Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/document/verify
     │ { user_id, document_type, document_image }
     ▼
┌─────────────────┐
│   API Handler   │
│  (Gin Router)   │
└────┬────────────┘
     │ Generate request_id, timestamp
     │ Publish to queue
     ▼
┌──────────────────────┐
│   RabbitMQ Queue     │
│ vida.document.verify  │
└────┬─────────────────┘
     │ Consume message
     ▼
┌──────────────────────┐
│   Worker Process     │
│ handleDocumentVerify │
└────┬─────────────────┘
     │ Deserialize request
     │ Call VIDA API Client
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ document/verify      │
└────┬─────────────────┘
     │ HTTP Request
     │ Headers: Auth, Secret
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Validate document  │
│ - Extract info       │
│ - Verify authenticity│
└────┬─────────────────┘
     │ Response
     ▼
┌──────────────────────┐
│   Worker Process     │
│ - Log result         │
│ - Store (optional)   │
│ - Acknowledge msg    │
└──────────────────────┘
```

## 2. OCR Data Extraction Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/ocr/extract
     │ { user_id, document_type, document_image }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.ocr.extraction
     ▼
┌──────────────────────┐
│   Worker: handleOCR  │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ ocr/extract          │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - OCR processing     │
│ - Extract structured│
│   data              │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   extracted_data: {  │
│     name, nik, dob,  │
│     address...       │
│   }                  │
│ }                    │
└──────────────────────┘
```

## 3. Liveness Detection Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/liveness/detect
     │ { user_id, video_base64 }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.liveness.detection
     ▼
┌──────────────────────┐
│ Worker: handleLiveness│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ liveness/detect      │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Analyze video      │
│ - Detect movements   │
│ - Verify liveness    │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   is_live: true,     │
│   confidence: 0.98   │
│ }                    │
└──────────────────────┘
```

## 4. Face Match Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/face/match
     │ { user_id, reference_image, compare_image }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.face.match
     ▼
┌──────────────────────┐
│ Worker: handleFaceMatch│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ face/match           │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Extract features   │
│ - Compare faces      │
│ - Calculate similarity│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   match: true,       │
│   similarity: 0.97   │
│ }                    │
└──────────────────────┘
```

## 5. Demographic Verification Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/demographic/verify
     │ { user_id, nik, full_name, date_of_birth }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.demographic.verification
     ▼
┌──────────────────────┐
│ Worker: handleDemographic│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ demographic/verify   │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Query gov database │
│ - Compare data       │
│ - Verify match       │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   verified: true,    │
│   data: {...}        │
│ }                    │
└──────────────────────┘
```

## 6. Digital Signature Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/signature/create
     │ { user_id, document_hash, document_type }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.digital.signature
     ▼
┌──────────────────────┐
│ Worker: handleSignature│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ signature/create     │
└────┬─────────────────┘
     │ (Requires valid certificate)
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Validate cert      │
│ - Create signature   │
│ - Attach to document │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   signature_hash,    │
│   signed_doc_url     │
│ }                    │
└──────────────────────┘
```

## 7. Digital Certificate Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/certificate/issue
     │ { user_id }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.digital.certificate
     ▼
┌──────────────────────┐
│ Worker: handleCertificate│
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ certificate/issue    │
└────┬─────────────────┘
     │ (Requires completed verification)
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - Validate identity  │
│ - Issue certificate  │
│ - PSrE compliant     │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   certificate_id,    │
│   certificate_url,   │
│   expires_at         │
│ }                    │
└──────────────────────┘
```

## 8. Income Verification Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ POST /api/v1/income/verify
     │ { user_id, document_type, document_image }
     ▼
┌─────────────────┐
│   API Handler   │
└────┬────────────┘
     │ Queue: vida.income.verification
     ▼
┌──────────────────────┐
│ Worker: handleIncome │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│    VIDA API Client   │
│ POST /api/v1/        │
│ income/verify        │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│   VIDA Platform      │
│ - OCR processing     │
│ - AI extraction      │
│ - Verify income data │
└────┬─────────────────┘
     │
     ▼
┌──────────────────────┐
│ Response:            │
│ {                    │
│   verified: true,    │
│   income_data: {...}  │
│ }                    │
└──────────────────────┘
```

## Webhook Flow (All Features)

```
┌──────────────────────┐
│   VIDA Platform       │
│ (After processing)    │
└────┬─────────────────┘
     │ POST /webhooks/vida
     │ { event_type, request_id, status, data }
     ▼
┌──────────────────────┐
│  Webhook Handler      │
│ VIDAWebhookHandler    │
└────┬─────────────────┘
     │ 1. Read body
     │ 2. Verify signature
     │ 3. Parse JSON
     ▼
┌──────────────────────┐
│  Event Router        │
│ (Switch on event_type)│
└────┬─────────────────┘
     │
     ├─▶ document.verification.completed
     │   └─▶ handleDocumentVerificationWebhook
     │
     ├─▶ ocr.extraction.completed
     │   └─▶ handleOCRExtractionWebhook
     │
     ├─▶ liveness.detection.completed
     │   └─▶ handleLivenessDetectionWebhook
     │
     ├─▶ face.match.completed
     │   └─▶ handleFaceMatchWebhook
     │
     ├─▶ demographic.verification.completed
     │   └─▶ handleDemographicVerificationWebhook
     │
     ├─▶ digital.signature.completed
     │   └─▶ handleDigitalSignatureWebhook
     │
     ├─▶ digital.certificate.issued
     │   └─▶ handleDigitalCertificateWebhook
     │
     └─▶ income.verification.completed
         └─▶ handleIncomeVerificationWebhook
```

## Complete User Onboarding Flow

```
┌─────────────────────────────────────────────────────────────┐
│                    User Onboarding Flow                    │
└─────────────────────────────────────────────────────────────┘

Step 1: Document Verification
  Client → API → Queue → Worker → VIDA → Verify KTP
  ✓ Document verified

Step 2: OCR Extraction
  Client → API → Queue → Worker → VIDA → Extract data
  ✓ Data extracted (NIK, Name, DOB, Address)

Step 3: Liveness Detection
  Client → API → Queue → Worker → VIDA → Check liveness
  ✓ Person is live

Step 4: Face Match
  Client → API → Queue → Worker → VIDA → Compare faces
  ✓ Faces matched

Step 5: Demographic Verification
  Client → API → Queue → Worker → VIDA → Verify with gov DB
  ✓ Demographic verified

Step 6: Issue Digital Certificate
  Client → API → Queue → Worker → VIDA → Issue certificate
  ✓ Certificate issued (PSrE compliant)

Step 7: Ready for Digital Signatures
  Client → API → Queue → Worker → VIDA → Sign documents
  ✓ Documents can be signed
```

## RabbitMQ Architecture

```
┌─────────────────────────────────────────────────────────┐
│                  RabbitMQ Broker                        │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  Exchange: (default - direct)                           │
│                                                          │
│  Queues (All durable):                                  │
│  ┌──────────────────────────────────────┐               │
│  │ vida.document.verification          │               │
│  │ └─ Workers consume from here         │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.ocr.extraction                  │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.liveness.detection             │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.face.match                     │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.demographic.verification        │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.digital.signature               │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.digital.certificate             │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  ┌──────────────────────────────────────┐               │
│  │ vida.income.verification             │               │
│  └──────────────────────────────────────┘               │
│                                                          │
│  Message Flow:                                          │
│  API Publisher → Queue → Worker Consumer → VIDA API    │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

## Error Handling Flow

```
┌─────────────────────────────────────────────────────────┐
│                    Error Handling                       │
└─────────────────────────────────────────────────────────┘

Processing Request
    │
    ├─▶ Success
    │   └─▶ Worker processes
    │       └─▶ Acknowledge message
    │           └─▶ Message removed from queue
    │
    └─▶ Error
        │
        ├─▶ Temporary Error (Network, Timeout)
        │   └─▶ Log error
        │       └─▶ Nack(requeue=true)
        │           └─▶ Message goes back to queue
        │               └─▶ Retry with backoff
        │
        └─▶ Permanent Error (Invalid data, Auth failed)
            └─▶ Log error
                └─▶ Nack(requeue=false)
                    └─▶ Message to DLQ
                        └─▶ Manual review needed
```

## Status Check Flow

```
┌──────────┐
│  Client  │
└────┬─────┘
     │ GET /api/v1/status/:request_id
     ▼
┌─────────────────┐
│  API Handler    │
│  CheckStatus    │
└────┬────────────┘
     │
     ├─▶ Option 1: Query Database
     │   └─▶ Return stored status
     │
     └─▶ Option 2: Query VIDA API
         └─▶ VIDA API: GET /api/v1/status/:request_id
             └─▶ Return current status
```

