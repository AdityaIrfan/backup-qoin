# Webhook Architecture - Should All Processes Use Webhooks?

## Current Implementation Analysis

Looking at the code, there are **TWO ways** results are handled:

### 1. Synchronous Response (Current Workers)
```go
// In workers/workers.go
func handleDocumentVerification(msg []byte) error {
    client := vida.NewClient()
    response, err := client.DocumentVerification(req) // ← Waits for response
    
    // Worker gets result immediately
    log.Printf("Completed: %s - Status: %s", req.RequestID, response.Status)
    return nil
}
```

### 2. Webhook (Configured but may be redundant)
```go
// In api/webhooks.go
func (h *Handler) VIDAWebhookHandler(c *gin.Context) {
    // Receives webhook from VIDA Platform
    // But worker already got response synchronously
}
```

## The Question: Should All Use Webhooks?

### Answer: It Depends on VIDA API Design

There are **two possible API designs**:

---

## Option 1: Hybrid Approach (If VIDA API Returns Immediately)

If VIDA API returns immediately with a status like "processing":

```
Worker → VIDA API
VIDA API → Response: { "status": "processing", "request_id": "abc123" }
Worker → Logs and moves on
Later → Webhook arrives with final result
```

**Flow:**
```
1. Worker submits request
2. VIDA returns: "Request accepted, processing..."
3. Worker acknowledges message (doesn't wait)
4. Later: Webhook arrives with final result
```

**This is ideal!** ✅

---

## Option 2: Synchronous Response (If VIDA API Blocks)

If VIDA API blocks until processing completes:

```
Worker → VIDA API (waits 30-60 seconds)
VIDA API → Response: { "status": "completed", ... }
Worker → Gets result immediately
```

**Problem:**
- Worker thread is blocked for 30-60 seconds
- Less scalable
- Webhooks become redundant

---

## Recommended Architecture: Webhook-Only

### For True Asynchronous Processing

**All processes should use webhooks** for final results:

```
┌─────────────────────────────────────────────────────────────┐
│              Webhook-Only Architecture                      │
└─────────────────────────────────────────────────────────────┘

Step 1: Client Request
    ↓
Step 2: API → RabbitMQ Queue
    ↓
Step 3: Worker Submits to VIDA
    ├─ Calls VIDA API
    ├─ VIDA returns: "Request queued/processing"
    └─ Worker acknowledges message ✅ (doesn't wait)
    ↓
Step 4: VIDA Processes (Background)
    └─ Takes 30-60 seconds
    ↓
Step 5: WEBHOOK (Final Result)
    └─ VIDA → POST /webhooks/vida
    └─ Contains final result
    ↓
Step 6: Webhook Handler
    ├─ Updates database
    ├─ Notifies user
    └─ Triggers follow-up actions
```

### Benefits

1. ✅ **Workers Don't Block**
   - Submit request and move on
   - Process more requests

2. ✅ **Handles Long Processing**
   - Some verifications take 30-60 seconds
   - Webhooks handle this gracefully

3. ✅ **Better Scalability**
   - Workers are free to process next message
   - More requests processed per second

4. ✅ **Reliability**
   - If worker crashes, webhook still delivers
   - No lost results

5. ✅ **True Async**
   - Matches RabbitMQ async pattern
   - Complete event-driven architecture

---

## Updated Implementation (Webhook-Only)

### Worker Changes

```go
func handleDocumentVerification(msg []byte) error {
    var req models.DocumentVerificationRequest
    json.Unmarshal(msg, &req)
    
    // Save request with "pending" status
    db.SaveRequest(req.RequestID, "pending", req)
    
    client := vida.NewClient()
    
    // Submit request, get immediate response (not final result)
    submissionResp, err := client.SubmitDocumentVerification(req)
    if err != nil {
        db.UpdateRequest(req.RequestID, "failed", err.Error())
        return err
    }
    
    // Update status to "processing"
    db.UpdateRequest(req.RequestID, "processing", submissionResp)
    
    // Worker acknowledges message (doesn't wait for final result)
    log.Printf("Request submitted: %s - Waiting for webhook", req.RequestID)
    return nil // Worker is free!
}

// Later, webhook arrives:
func handleDocumentVerificationWebhook(webhook models.VIDAWebhook) {
    // Update with final result
    db.UpdateRequest(
        webhook.RequestID,
        webhook.Status, // "completed" or "failed"
        webhook.Data,
    )
    
    // Notify user
    notifyUser(webhook.RequestID, webhook.Status)
    
    // Trigger next step if needed
    if webhook.Status == "completed" {
        triggerNextStep(webhook.RequestID)
    }
}
```

### VIDA Client Changes

```go
// Submit request (returns immediately, doesn't wait for processing)
func (c *Client) SubmitDocumentVerification(req models.DocumentVerificationRequest) (*SubmissionResponse, error) {
    resp, err := c.makeRequest("POST", "/api/v1/document/verify", req)
    // ...
    
    // VIDA API returns immediately with submission confirmation
    // Not the final result!
    return &SubmissionResponse{
        RequestID: response.RequestID,
        Status: "processing", // or "queued"
        Message: "Request submitted, processing will complete soon",
    }, nil
}
```

---

## Status Tracking

When using webhooks, track status:

```
1. Request Created
   status = "pending"
   stored in database
   
2. Submitted to VIDA
   status = "processing"
   updated in database
   
3. Webhook Received
   status = "completed" or "failed"
   final result stored in database
```

### Database Schema

```sql
CREATE TABLE verification_requests (
    request_id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255),
    feature_type VARCHAR(50),
    status VARCHAR(50), -- pending, processing, completed, failed
    request_data JSONB,
    response_data JSONB,
    created_at TIMESTAMP,
    completed_at TIMESTAMP
);
```

---

## Comparison

| Aspect | Synchronous (Current) | Webhook-Only (Recommended) |
|--------|----------------------|---------------------------|
| Worker Blocking | ❌ Blocks for 30-60s | ✅ No blocking |
| Scalability | ⚠️ Limited | ✅ Better |
| Long Processing | ❌ Problem | ✅ Handles well |
| Complexity | ✅ Simple | ⚠️ Need status tracking |
| Reliability | ⚠️ Lost if worker crashes | ✅ Webhook delivers |
| Architecture | ⚠️ Semi-async | ✅ Fully async |

---

## Answer to Your Question

### "So all processes will use webhook, don't it?"

**Current Implementation:**
- ❌ No, workers get synchronous responses
- ⚠️ Webhooks are configured but not fully utilized

**Recommended:**
- ✅ **Yes, all processes should use webhooks for final results**
- ✅ Workers submit requests and move on
- ✅ Webhooks deliver final results asynchronously

**Why:**
- Better scalability
- No worker blocking
- Handles long processing times
- True asynchronous architecture
- More reliable

---

## Summary

**For true asynchronous processing with RabbitMQ:**

1. ✅ **Use webhooks for all features** (final results)
2. ✅ Workers submit requests, don't wait
3. ✅ Track status in database
4. ✅ Webhooks update final status
5. ✅ Notify users when webhook arrives

This creates a **fully asynchronous, event-driven architecture** that scales well.

