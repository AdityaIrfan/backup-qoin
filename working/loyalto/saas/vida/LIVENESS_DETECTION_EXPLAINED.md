# Liveness Detection - How It Works

## What is Liveness Detection?

Liveness detection verifies that a **real person** is present, not:
- ❌ A photo of a person
- ❌ A video recording
- ❌ A deepfake
- ❌ A mask

It ensures the person is **alive and present** during verification.

---

## How Liveness Detection Works

### Method 1: Video Recording (Most Common)

```
User records a short video (5-10 seconds)
    ↓
VIDA Platform analyzes:
    ├─ Face movements
    ├─ Eye blinks
    ├─ Head movements
    ├─ 3D depth detection
    └─ Anti-spoofing checks
    ↓
Result: Is the person live?
```

### Method 2: Interactive Challenge (More Secure)

```
VIDA Platform gives instructions:
    "Turn your head left"
    "Blink your eyes"
    "Smile"
    ↓
User performs actions in real-time
    ↓
VIDA Platform verifies:
    ├─ Actions performed correctly
    ├─ Real-time response
    └─ Natural movements
    ↓
Result: Person is live
```

---

## WebSocket vs REST API

### Question: Should Liveness Use WebSocket?

**Short Answer:** It depends on the implementation method.

### Option 1: Video Upload (REST API) ✅ Current Implementation

```
User → Records video (5-10 seconds)
    ↓
User → Uploads video via REST API
    ↓
VIDA Platform → Processes video
    ↓
Result → Webhook or API response
```

**Pros:**
- ✅ Simple to implement
- ✅ Works with current REST API
- ✅ No need for WebSocket infrastructure
- ✅ Easier to handle on mobile apps

**Cons:**
- ⚠️ User records video first, then uploads
- ⚠️ Less real-time interaction

**When to use:**
- Mobile apps (easier to record video)
- Simple implementations
- When real-time interaction isn't needed

---

### Option 2: Real-Time Streaming (WebSocket) ✅ Better UX

```
User → Opens camera in browser/app
    ↓
WebSocket Connection → Established
    ↓
VIDA Platform → Sends instructions:
    "Turn your head left"
    "Blink your eyes"
    ↓
User → Performs actions in real-time
    ↓
WebSocket → Streams video frames
    ↓
VIDA Platform → Analyzes in real-time
    ↓
WebSocket → Sends feedback:
    "Good! Now smile"
    ↓
VIDA Platform → Completes verification
    ↓
WebSocket → Sends result
```

**Pros:**
- ✅ Real-time interaction
- ✅ Better user experience
- ✅ Immediate feedback
- ✅ More secure (harder to fake)

**Cons:**
- ⚠️ More complex to implement
- ⚠️ Requires WebSocket infrastructure
- ⚠️ Higher bandwidth usage

**When to use:**
- Web applications
- When you need real-time feedback
- When security is critical

---

## Current Implementation Analysis

### Current Code (REST API)

```go
// In vida/client.go
func (c *Client) LivenessDetection(req models.LivenessDetectionRequest) (*models.LivenessDetectionResponse, error) {
    resp, err := c.makeRequest("POST", "/api/v1/liveness/detect", req)
    // ...
}
```

**This uses REST API:**
- User uploads video (base64 or URL)
- VIDA processes it
- Returns result

**Flow:**
```
1. User records video (in app)
2. User uploads video via POST /api/v1/liveness/detect
3. VIDA Platform processes video
4. Returns result (or webhook)
```

---

## Recommended: Hybrid Approach

### Best of Both Worlds

```
┌─────────────────────────────────────────────────────────────┐
│              Hybrid Liveness Detection Flow                 │
└─────────────────────────────────────────────────────────────┘

Option A: Video Upload (REST API) - For Mobile Apps
    │
    User records video → Uploads via REST API
    │
    ✅ Simple, works everywhere

Option B: Real-Time (WebSocket) - For Web Apps
    │
    User opens camera → WebSocket connection
    │
    ✅ Better UX, real-time feedback
```

---

## Complete Flow: REST API + Webhook

### Current Implementation Flow

```
Step 1: User Records Video
    │
    User opens camera in app
    Records 5-10 second video
    │
    ▼
Step 2: Client Uploads Video
    │
    Client → POST /api/v1/liveness/detect
    {
      "user_id": "user123",
      "video_base64": "base64_encoded_video"
      // OR
      "video_url": "https://example.com/video.mp4"
    }
    │
    ▼
Step 3: API Handler
    │
    ├─ Validates request
    ├─ Generates request_id
    └─ Publishes to RabbitMQ queue
    │
    ▼
Step 4: Immediate Response
    │
    API → Client: { "status": "queued", "request_id": "abc123" }
    │
    Client shows: "Processing your video..."
    │
    ▼
Step 5: Worker Process
    │
    Worker consumes message
    │
    ▼
Step 6: Submit to VIDA
    │
    Worker → VIDA API: POST /api/v1/liveness/detect
    │
    VIDA API → Response: { "status": "processing", "request_id": "abc123" }
    │
    Worker acknowledges message ✅
    │
    ▼
Step 7: VIDA Processing (Background)
    │
    VIDA Platform analyzes video:
    ├─ Face detection
    ├─ Movement analysis
    ├─ Blink detection
    ├─ 3D depth verification
    ├─ Anti-spoofing checks
    └─ Liveness score calculation
    │
    Takes: 10-30 seconds
    │
    ▼
Step 8: WEBHOOK (Final Result)
    │
    VIDA Platform → POST /webhooks/vida
    {
      "event_type": "liveness.detection.completed",
      "request_id": "abc123",
      "status": "completed",
      "data": {
        "is_live": true,
        "confidence": 0.98,
        "liveness_score": 0.95
      }
    }
    │
    ▼
Step 9: Webhook Handler
    │
    ├─ Updates database
    ├─ Sends push notification to user
    └─ Updates UI: "Liveness verified!"
    │
    ▼
Step 10: User Sees Result
    │
    User receives notification
    User checks app → "Liveness verified ✓"
```

---

## Complete Flow: WebSocket (Alternative)

### Real-Time WebSocket Flow

```
Step 1: User Opens Camera
    │
    User clicks "Start Verification"
    Browser/app opens camera
    │
    ▼
Step 2: WebSocket Connection
    │
    Client → WebSocket: ws://api.vida.id/liveness/stream
    │
    Connection established
    │
    ▼
Step 3: VIDA Sends Instructions
    │
    WebSocket → Client:
    {
      "action": "instruction",
      "message": "Turn your head left"
    }
    │
    Client shows: "Turn your head left"
    │
    ▼
Step 4: User Performs Action
    │
    User turns head left
    Camera captures video frames
    │
    ▼
Step 5: Stream Video Frames
    │
    Client → WebSocket: (video frames)
    │
    Continuous streaming
    │
    ▼
Step 6: Real-Time Analysis
    │
    VIDA Platform analyzes frames:
    ├─ Head movement detected ✓
    ├─ Natural movement ✓
    └─ Real person ✓
    │
    ▼
Step 7: Next Instruction
    │
    WebSocket → Client:
    {
      "action": "instruction",
      "message": "Blink your eyes"
    }
    │
    ▼
Step 8: User Blinks
    │
    User blinks
    │
    ▼
Step 9: Final Verification
    │
    VIDA Platform completes analysis
    │
    ▼
Step 10: Result via WebSocket
    │
    WebSocket → Client:
    {
      "action": "completed",
      "is_live": true,
      "confidence": 0.98
    }
    │
    ▼
Step 11: Webhook (Optional)
    │
    VIDA Platform → POST /webhooks/vida
    {
      "event_type": "liveness.detection.completed",
      "request_id": "abc123",
      "status": "completed",
      "data": { "is_live": true }
    }
    │
    (For server-side processing)
```

---

## Comparison: REST API vs WebSocket

| Aspect | REST API (Current) | WebSocket (Alternative) |
|--------|-------------------|------------------------|
| **Implementation** | ✅ Simple | ⚠️ More complex |
| **User Experience** | ⚠️ Record then wait | ✅ Real-time feedback |
| **Mobile Apps** | ✅ Works well | ⚠️ More complex |
| **Web Apps** | ⚠️ Less interactive | ✅ Better UX |
| **Security** | ✅ Good | ✅ Better (real-time) |
| **Bandwidth** | ✅ Lower | ⚠️ Higher (streaming) |
| **Infrastructure** | ✅ Simple | ⚠️ Need WebSocket server |
| **Webhook** | ✅ Yes | ✅ Yes (for server) |

---

## Does Liveness Use Webhooks?

### Answer: Yes! ✅

**Both approaches use webhooks:**

1. **REST API Approach:**
   - User uploads video
   - VIDA processes
   - **Webhook delivers final result**

2. **WebSocket Approach:**
   - Real-time interaction
   - WebSocket delivers result to client
   - **Webhook also sent to server** (for database, logging, etc.)

### Why Webhooks Are Still Needed

Even with WebSocket:
- ✅ Server needs to know result (for database)
- ✅ Other services need notification
- ✅ Audit logging
- ✅ Follow-up actions

---

## Recommended Implementation

### For Your Use Case

**Current Implementation (REST API) is good for:**
- ✅ Mobile apps
- ✅ Simple integration
- ✅ Quick implementation

**Consider WebSocket if:**
- You need real-time feedback
- Building web application
- Security is critical
- Better user experience needed

### Hybrid Solution

```go
// Support both methods
type LivenessDetectionRequest struct {
    // Method 1: Video upload
    VideoBase64 string `json:"video_base64,omitempty"`
    VideoURL    string `json:"video_url,omitempty"`
    
    // Method 2: WebSocket (if supported)
    UseWebSocket bool   `json:"use_websocket,omitempty"`
    WebSocketID  string `json:"websocket_id,omitempty"`
}
```

---

## Summary

### How Liveness Works

1. **User records video** (5-10 seconds) OR **streams via WebSocket**
2. **VIDA Platform analyzes:**
   - Face movements
   - Eye blinks
   - Head movements
   - 3D depth
   - Anti-spoofing
3. **Result:** Is person live? (true/false + confidence score)

### WebSocket vs REST API

- **REST API (Current):** ✅ Simple, works everywhere, good for mobile
- **WebSocket:** ✅ Better UX, real-time, good for web apps
- **Recommendation:** Start with REST API, add WebSocket if needed

### Webhooks

- ✅ **Yes, liveness uses webhooks** for final result
- ✅ Webhook arrives after VIDA Platform finishes processing
- ✅ Even with WebSocket, webhook is sent to server
- ✅ Webhook updates database, notifies user, triggers actions

### Current Flow

```
User uploads video → REST API → RabbitMQ → Worker → VIDA API
                                                      ↓
                                              VIDA processes
                                                      ↓
                                              WEBHOOK → Handler
                                                      ↓
                                              Update database
```

**This is correct!** ✅

