# VIDA Webhooks - How They Work

## What Are Webhooks?

Webhooks are **asynchronous callbacks** from VIDA Platform to your application. They notify you when a verification process is **completed** (or fails), even if it takes time.

## Why Webhooks Are Needed

### The Problem with Synchronous Processing

```
❌ Without Webhooks:
Client → API → VIDA Platform (takes 30 seconds to process)
Client waits... (HTTP connection stays open)
Client receives response after 30 seconds
```

**Issues:**
- HTTP timeout (most servers timeout after 30-60 seconds)
- Client waits for long time
- Poor user experience
- Resource waste (connection stays open)

### The Solution with Webhooks

```
✅ With Webhooks:
Client → API → VIDA Platform
API responds immediately: "Request queued" (200 OK)
Client can continue other work

Later (30 seconds):
VIDA Platform → Webhook → Your Server
Webhook: "Processing completed! Here's the result"
Your server handles the result
```

**Benefits:**
- ✅ Immediate response to client
- ✅ No timeout issues
- ✅ Better user experience
- ✅ Efficient resource usage

---

## Where Webhooks Fit in the Flow

### Complete Flow with Webhooks

```
┌─────────────────────────────────────────────────────────────┐
│                    Step-by-Step Flow                        │
└─────────────────────────────────────────────────────────────┘

Step 1: Client Request
    │
    Client → POST /api/v1/document/verify
    │
    ▼
Step 2: API Handler
    │
    ├─ Validates request
    ├─ Generates request_id
    └─ Publishes to RabbitMQ queue
    │
    ▼
Step 3: Immediate Response
    │
    API → Client: { "status": "queued", "request_id": "abc123" }
    │
    Client receives response immediately (no waiting!)
    │
    ▼
Step 4: RabbitMQ Queue
    │
    Message stored in: vida.document.verification
    │
    ▼
Step 5: Worker Process
    │
    Worker consumes message from queue
    │
    ▼
Step 6: VIDA API Call
    │
    Worker → VIDA Platform: POST /api/v1/document/verify
    │
    ▼
Step 7: VIDA Processing (Takes Time)
    │
    VIDA Platform processes:
    ├─ Document validation (10 seconds)
    ├─ Image analysis (10 seconds)
    └─ Result generation (10 seconds)
    │
    Total: ~30 seconds
    │
    ▼
Step 8: VIDA API Response
    │
    VIDA Platform → Worker: { "status": "completed", ... }
    │
    Worker logs result
    │
    ▼
Step 9: WEBHOOK (Asynchronous Callback)
    │
    VIDA Platform → POST /webhooks/vida
    │
    {
      "event_type": "document.verification.completed",
      "request_id": "abc123",
      "status": "completed",
      "data": {
        "verified": true,
        "confidence": 0.95
      }
    }
    │
    ▼
Step 10: Webhook Handler
    │
    Your server receives webhook
    ├─ Verifies signature (security)
    ├─ Processes event
    ├─ Updates database
    ├─ Notifies user (optional)
    └─ Triggers follow-up actions (optional)
```

---

## Webhook Timeline

### Visual Timeline

```
Time 0s:   Client sends request
           ↓
           API responds immediately: "Queued"
           ↓
           Client continues (doesn't wait)

Time 1s:   Worker picks up message from queue
           ↓
           Worker calls VIDA API

Time 1-30s: VIDA Platform processes (this takes time)
            ├─ Document validation
            ├─ Image analysis
            └─ Result generation

Time 30s:  VIDA Platform completes processing
           ↓
           VIDA Platform sends WEBHOOK
           ↓
           POST /webhooks/vida
           {
             "event_type": "document.verification.completed",
             "request_id": "abc123",
             "status": "completed",
             "data": { ... }
           }
           ↓
           Your webhook handler processes it
```

---

## When Webhooks Are Triggered

Webhooks are sent by VIDA Platform when:

### 1. Processing Completes Successfully
```json
{
  "event_type": "document.verification.completed",
  "request_id": "abc123",
  "status": "completed",
  "data": {
    "verified": true,
    "confidence": 0.95
  }
}
```

### 2. Processing Fails
```json
{
  "event_type": "document.verification.completed",
  "request_id": "abc123",
  "status": "failed",
  "data": {
    "error": "Document quality too low",
    "reason": "Blurry image"
  }
}
```

### 3. Status Changes
```json
{
  "event_type": "document.verification.status_changed",
  "request_id": "abc123",
  "status": "processing",
  "data": {
    "progress": 50,
    "message": "Analyzing document..."
  }
}
```

---

## Webhook Events for Each Feature

### Document Verification
```
Event: document.verification.completed
Triggered: When document verification finishes
```

### OCR Data Extraction
```
Event: ocr.extraction.completed
Triggered: When OCR extraction finishes
```

### Liveness Detection
```
Event: liveness.detection.completed
Triggered: When liveness detection finishes
```

### Face Match
```
Event: face.match.completed
Triggered: When face matching finishes
```

### Demographic Verification
```
Event: demographic.verification.completed
Triggered: When demographic verification finishes
```

### Digital Signature
```
Event: digital.signature.completed
Triggered: When digital signature is created
```

### Digital Certificate
```
Event: digital.certificate.issued
Triggered: When digital certificate is issued
```

### Income Verification
```
Event: income.verification.completed
Triggered: When income verification finishes
```

---

## Webhook Handler Implementation

### Current Implementation

```go
// In api/webhooks.go

func (h *Handler) VIDAWebhookHandler(c *gin.Context) {
    // 1. Read request body
    bodyBytes, err := io.ReadAll(c.Request.Body)
    
    // 2. Verify signature (security)
    if cfg.WebhookSecret != "" {
        signature := c.GetHeader("X-VIDA-Signature")
        if !verifyWebhookSignature(bodyBytes, signature, cfg.WebhookSecret) {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
            return
        }
    }
    
    // 3. Parse webhook data
    var webhook models.VIDAWebhook
    json.Unmarshal(bodyBytes, &webhook)
    
    // 4. Route to appropriate handler based on event_type
    switch webhook.EventType {
    case "document.verification.completed":
        h.handleDocumentVerificationWebhook(c, webhook)
    case "ocr.extraction.completed":
        h.handleOCRExtractionWebhook(c, webhook)
    // ... other events
    }
    
    // 5. Respond to VIDA Platform
    c.JSON(http.StatusOK, gin.H{"message": "Webhook processed"})
}
```

---

## Practical Use Cases

### Use Case 1: Update Database

```go
func (h *Handler) handleDocumentVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
    // Update database with verification result
    db.UpdateVerificationStatus(
        webhook.RequestID,
        webhook.Status,
        webhook.Data,
    )
}
```

**When this happens:**
- VIDA Platform finishes processing
- Sends webhook to your server
- Your server updates database
- User can check status later

---

### Use Case 2: Notify User

```go
func (h *Handler) handleDocumentVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
    // Update database
    db.UpdateVerificationStatus(webhook.RequestID, webhook.Status)
    
    // Notify user
    if webhook.Status == "completed" {
        notificationService.SendPushNotification(
            userId,
            "Your document verification is complete!",
        )
    }
}
```

**When this happens:**
- User submitted document
- User received immediate response: "Queued"
- User continues using app
- Later: Webhook arrives → User gets push notification
- User checks app → Sees verification result

---

### Use Case 3: Trigger Follow-up Actions

```go
func (h *Handler) handleDocumentVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
    if webhook.Status == "completed" && webhook.Data["verified"] == true {
        // Document verified successfully
        // Trigger next step: Liveness Detection
        
        livenessRequest := models.LivenessDetectionRequest{
            RequestID: generateID(),
            UserID: webhook.Data["user_id"],
            // ...
        }
        
        // Queue next verification step
        workers.PublishToQueue("vida.liveness.detection", livenessRequest)
    }
}
```

**When this happens:**
- Document verification completes
- Webhook triggers next step automatically
- Liveness detection starts
- Automated verification pipeline

---

### Use Case 4: Update User Status

```go
func (h *Handler) handleDigitalCertificateWebhook(c *gin.Context, webhook models.VIDAWebhook) {
    if webhook.Status == "issued" {
        // Certificate issued successfully
        db.UpdateUserStatus(
            webhook.Data["user_id"],
            "certificate_issued",
        )
        
        // User can now sign documents
        db.EnableDigitalSigning(webhook.Data["user_id"])
    }
}
```

**When this happens:**
- User completes all verifications
- Digital certificate is issued
- Webhook updates user status
- User can now use digital signature features

---

## Webhook vs API Response

### Initial API Response (Synchronous)

```
Client → POST /api/v1/document/verify
    ↓
API → Response (immediate):
{
  "request_id": "abc123",
  "status": "queued",
  "message": "Request has been queued"
}
```

**Purpose**: Tell client "I received your request, it's being processed"

---

### Webhook (Asynchronous)

```
VIDA Platform → POST /webhooks/vida
    ↓
Webhook payload:
{
  "event_type": "document.verification.completed",
  "request_id": "abc123",
  "status": "completed",
  "data": {
    "verified": true,
    "confidence": 0.95,
    "details": "Document verified successfully"
  }
}
```

**Purpose**: Tell your server "Processing is done, here's the result"

---

## Webhook Security

### Signature Verification

VIDA Platform signs webhooks with HMAC-SHA256 to ensure authenticity:

```go
func verifyWebhookSignature(bodyBytes []byte, signature, secret string) bool {
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(bodyBytes)
    expectedSignature := hex.EncodeToString(mac.Sum(nil))
    
    return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
```

**Why this matters:**
- Prevents fake webhooks
- Ensures webhook is from VIDA Platform
- Protects against webhook spoofing

---

## Complete Example: Banking App Flow

### Scenario: Customer Opens Account

```
Step 1: Customer submits KTP photo
    │
    Client → POST /api/v1/document/verify
    │
    API → Response (immediate):
    {
      "request_id": "req_123",
      "status": "queued"
    }
    │
    Customer sees: "Verifying your document..."

Step 2: Background Processing
    │
    Worker → VIDA Platform
    │
    VIDA Platform processes (30 seconds)
    │
    VIDA Platform → Webhook (after 30 seconds):
    POST /webhooks/vida
    {
      "event_type": "document.verification.completed",
      "request_id": "req_123",
      "status": "completed",
      "data": {
        "verified": true,
        "confidence": 0.95
      }
    }

Step 3: Webhook Handler Processes
    │
    ├─ Updates database: Document verified ✓
    ├─ Sends push notification to customer
    └─ Updates UI: "Document verified! Continue with next step"
    │
    Customer sees: "Your document has been verified!"
    Customer can proceed to next step
```

---

## Summary

### Where Webhooks Work

1. **After VIDA Platform Processing**
   - VIDA Platform finishes processing
   - Webhook is automatically sent to your server

2. **Asynchronous Communication**
   - Doesn't block the initial API response
   - Happens in the background

3. **Status Updates**
   - Notifies your server when processing completes
   - Provides final results

4. **Event-Driven Architecture**
   - Triggers follow-up actions
   - Updates database
   - Notifies users

### Key Points

- ✅ **Webhooks are asynchronous** - They happen after initial processing
- ✅ **Webhooks provide results** - They contain the final verification result
- ✅ **Webhooks are secure** - Signature verification prevents spoofing
- ✅ **Webhooks enable automation** - Trigger follow-up actions automatically
- ✅ **Webhooks improve UX** - Users don't wait for long processing

### Flow Summary

```
Initial Request → Immediate Response → Background Processing → Webhook → Final Result
     (Client)         (Client)           (VIDA Platform)      (Your Server)  (Database)
```

