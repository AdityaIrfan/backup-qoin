# Liveness Detection - WebSocket Implementation Example

## WebSocket Implementation (Optional Enhancement)

This document shows how to implement WebSocket-based liveness detection if you want real-time interaction.

---

## WebSocket Flow

```
┌─────────────────────────────────────────────────────────────┐
│              WebSocket Liveness Detection                  │
└─────────────────────────────────────────────────────────────┘

Client                          WebSocket Server              VIDA Platform
  │                                    │                            │
  │─── Connect ───────────────────────▶│                            │
  │                                    │─── Initiate Session ──────▶│
  │                                    │◀── Session ID ─────────────│
  │◀── Connection Established ────────│                            │
  │                                    │                            │
  │─── Start Camera ──────────────────▶│                            │
  │                                    │                            │
  │                                    │─── Request Instructions ──▶│
  │                                    │◀── Instruction: "Turn left" │
  │◀── Instruction: "Turn left" ─────│                            │
  │                                    │                            │
  │─── Stream Video Frames ───────────▶│                            │
  │                                    │─── Analyze Frames ────────▶│
  │                                    │◀── Analysis Result ────────│
  │◀── Feedback: "Good!" ────────────│                            │
  │                                    │                            │
  │                                    │─── Next Instruction ───────▶│
  │                                    │◀── "Blink your eyes" ───────│
  │◀── Instruction: "Blink" ─────────│                            │
  │                                    │                            │
  │─── Stream Video Frames ───────────▶│                            │
  │                                    │─── Analyze Frames ────────▶│
  │                                    │◀── Analysis Result ────────│
  │◀── Feedback: "Good!" ────────────│                            │
  │                                    │                            │
  │                                    │─── Complete Verification ───▶│
  │                                    │◀── Final Result ───────────│
  │◀── Result: is_live=true ───────────│                            │
  │                                    │                            │
  │                                    │─── Webhook to Server ──────▶│
  │                                    │                            │
  │─── Close Connection ──────────────▶│                            │
```

---

## Implementation Example

### 1. WebSocket Handler

```go
// api/websocket.go

package api

import (
    "github.com/gorilla/websocket"
    "vida/vida"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true // In production, validate origin
    },
}

func (h *Handler) LivenessWebSocket(c *gin.Context) {
    // Upgrade HTTP connection to WebSocket
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to upgrade connection"})
        return
    }
    defer conn.Close()

    // Get user ID from query params
    userID := c.Query("user_id")
    requestID := generateRequestID()

    // Initialize VIDA session
    vidaClient := vida.NewClient()
    session, err := vidaClient.InitiateLivenessSession(userID, requestID)
    if err != nil {
        conn.WriteJSON(gin.H{"error": "Failed to initiate session"})
        return
    }

    // Send session info
    conn.WriteJSON(gin.H{
        "type": "session_started",
        "session_id": session.SessionID,
        "request_id": requestID,
    })

    // Handle messages
    for {
        var msg map[string]interface{}
        err := conn.ReadJSON(&msg)
        if err != nil {
            break
        }

        msgType := msg["type"].(string)

        switch msgType {
        case "video_frame":
            // Process video frame
            frameData := msg["frame"].(string) // Base64 encoded frame
            
            // Send to VIDA for analysis
            result, err := vidaClient.AnalyzeLivenessFrame(session.SessionID, frameData)
            if err != nil {
                conn.WriteJSON(gin.H{"error": err.Error()})
                continue
            }

            // Send feedback
            conn.WriteJSON(gin.H{
                "type": "analysis_result",
                "status": result.Status,
                "feedback": result.Feedback,
            })

            // If verification complete
            if result.Status == "completed" {
                conn.WriteJSON(gin.H{
                    "type": "verification_complete",
                    "is_live": result.IsLive,
                    "confidence": result.Confidence,
                })
                
                // Trigger webhook for server-side processing
                triggerWebhook(requestID, result)
                return
            }

        case "ready":
            // Client is ready, send first instruction
            instruction, err := vidaClient.GetNextInstruction(session.SessionID)
            if err != nil {
                conn.WriteJSON(gin.H{"error": err.Error()})
                continue
            }

            conn.WriteJSON(gin.H{
                "type": "instruction",
                "message": instruction.Message,
                "action": instruction.Action,
            })

        case "close":
            return
        }
    }
}
```

### 2. VIDA Client WebSocket Methods

```go
// vida/client.go

type LivenessSession struct {
    SessionID string `json:"session_id"`
    RequestID string `json:"request_id"`
}

type LivenessFrameResult struct {
    Status     string  `json:"status"`      // processing, completed
    Feedback   string  `json:"feedback"`    // "Good!", "Turn more", etc.
    IsLive     bool    `json:"is_live"`
    Confidence float64 `json:"confidence"`
}

type Instruction struct {
    Message string `json:"message"` // "Turn your head left"
    Action  string `json:"action"`   // "turn_left", "blink", "smile"
}

// InitiateLivenessSession starts a WebSocket-based liveness session
func (c *Client) InitiateLivenessSession(userID, requestID string) (*LivenessSession, error) {
    payload := map[string]string{
        "user_id":    userID,
        "request_id": requestID,
    }

    resp, err := c.makeRequest("POST", "/api/v1/liveness/session/initiate", payload)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var session LivenessSession
    if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
        return nil, err
    }

    return &session, nil
}

// AnalyzeLivenessFrame analyzes a single video frame
func (c *Client) AnalyzeLivenessFrame(sessionID, frameData string) (*LivenessFrameResult, error) {
    payload := map[string]string{
        "session_id": sessionID,
        "frame":      frameData,
    }

    resp, err := c.makeRequest("POST", "/api/v1/liveness/frame/analyze", payload)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result LivenessFrameResult
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return &result, nil
}

// GetNextInstruction gets the next instruction for user
func (c *Client) GetNextInstruction(sessionID string) (*Instruction, error) {
    resp, err := c.makeRequest("GET", fmt.Sprintf("/api/v1/liveness/session/%s/instruction", sessionID), nil)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var instruction Instruction
    if err := json.NewDecoder(resp.Body).Decode(&instruction); err != nil {
        return nil, err
    }

    return &instruction, nil
}
```

### 3. Client-Side JavaScript Example

```javascript
// Client-side WebSocket implementation

class LivenessDetection {
    constructor(wsURL, userID) {
        this.ws = new WebSocket(`${wsURL}?user_id=${userID}`);
        this.videoStream = null;
        this.setupEventHandlers();
    }

    setupEventHandlers() {
        this.ws.onopen = () => {
            console.log('WebSocket connected');
            this.startCamera();
        };

        this.ws.onmessage = (event) => {
            const data = JSON.parse(event.data);
            this.handleMessage(data);
        };

        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
        };

        this.ws.onclose = () => {
            console.log('WebSocket closed');
        };
    }

    async startCamera() {
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ 
                video: { width: 640, height: 480 } 
            });
            this.videoStream = stream;
            
            // Show video in UI
            const video = document.getElementById('video');
            video.srcObject = stream;

            // Send ready signal
            this.ws.send(JSON.stringify({ type: 'ready' }));

            // Start streaming frames
            this.streamFrames();
        } catch (error) {
            console.error('Camera error:', error);
        }
    }

    streamFrames() {
        const video = document.getElementById('video');
        const canvas = document.createElement('canvas');
        const ctx = canvas.getContext('2d');
        canvas.width = video.videoWidth;
        canvas.height = video.videoHeight;

        setInterval(() => {
            ctx.drawImage(video, 0, 0);
            const frameData = canvas.toDataURL('image/jpeg', 0.8);
            
            // Send frame to server
            this.ws.send(JSON.stringify({
                type: 'video_frame',
                frame: frameData.split(',')[1] // Remove data:image/jpeg;base64, prefix
            }));
        }, 100); // Send frame every 100ms
    }

    handleMessage(data) {
        switch (data.type) {
            case 'session_started':
                console.log('Session started:', data.session_id);
                break;

            case 'instruction':
                // Show instruction to user
                document.getElementById('instruction').textContent = data.message;
                break;

            case 'analysis_result':
                // Show feedback
                if (data.feedback) {
                    document.getElementById('feedback').textContent = data.feedback;
                }
                break;

            case 'verification_complete':
                // Show result
                console.log('Verification complete:', data);
                document.getElementById('result').textContent = 
                    `Liveness: ${data.is_live ? 'Verified' : 'Failed'} (${data.confidence})`;
                
                // Stop camera
                if (this.videoStream) {
                    this.videoStream.getTracks().forEach(track => track.stop());
                }
                break;
        }
    }
}

// Usage
const liveness = new LivenessDetection('ws://localhost:8080/api/v1/liveness/ws', 'user123');
```

---

## When to Use WebSocket

### Use WebSocket When:
- ✅ Building web application
- ✅ Need real-time feedback
- ✅ Want better user experience
- ✅ Security is critical

### Use REST API When:
- ✅ Building mobile app
- ✅ Simple implementation needed
- ✅ Video upload is sufficient
- ✅ Don't need real-time interaction

---

## Summary

**Current Implementation (REST API):**
- ✅ Simple and works well
- ✅ Good for mobile apps
- ✅ Uses webhooks for final result

**WebSocket (Optional Enhancement):**
- ✅ Better UX with real-time feedback
- ✅ More secure (harder to fake)
- ✅ Still uses webhooks for server-side processing

**Recommendation:**
- Start with REST API (current implementation)
- Add WebSocket later if needed for better UX

