package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"vida/config"
	"vida/models"

	"github.com/gin-gonic/gin"
)

// VIDAWebhookHandler handles webhook callbacks from VIDA
func (h *Handler) VIDAWebhookHandler(c *gin.Context) {
	// Read body once for signature verification and JSON parsing
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}
	defer c.Request.Body.Close()

	// Verify webhook signature if configured
	cfg := config.AppConfig
	if cfg.WebhookSecret != "" {
		signature := c.GetHeader("X-VIDA-Signature")
		if !verifyWebhookSignature(bodyBytes, signature, cfg.WebhookSecret) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
			return
		}
	}

	var webhook models.VIDAWebhook
	if err := json.Unmarshal(bodyBytes, &webhook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process webhook based on event type
	switch webhook.EventType {
	case "document.verification.completed":
		h.handleDocumentVerificationWebhook(c, webhook)
	case "ocr.extraction.completed":
		h.handleOCRExtractionWebhook(c, webhook)
	case "liveness.detection.completed":
		h.handleLivenessDetectionWebhook(c, webhook)
	case "face.match.completed":
		h.handleFaceMatchWebhook(c, webhook)
	case "demographic.verification.completed":
		h.handleDemographicVerificationWebhook(c, webhook)
	case "digital.signature.completed":
		h.handleDigitalSignatureWebhook(c, webhook)
	case "digital.certificate.issued":
		h.handleDigitalCertificateWebhook(c, webhook)
	case "income.verification.completed":
		h.handleIncomeVerificationWebhook(c, webhook)
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Webhook received but event type not handled"})
	}

	c.JSON(http.StatusOK, gin.H{"message": "Webhook processed successfully"})
}

func (h *Handler) handleDocumentVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process document verification webhook
	// This is called when VIDA Platform finishes processing

	// Example actions:
	// 1. Update database with verification result
	// 2. Notify user via push notification/email
	// 3. Trigger next step in verification flow
	// 4. Update user status in your system

	log.Printf("Document verification webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleOCRExtractionWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process OCR extraction webhook
	// Called when VIDA Platform finishes OCR extraction

	// Example: Store extracted data in database
	log.Printf("OCR extraction webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleLivenessDetectionWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process liveness detection webhook
	// Called when VIDA Platform finishes liveness detection

	// Example: Update verification status
	log.Printf("Liveness detection webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleFaceMatchWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process face match webhook
	// Called when VIDA Platform finishes face matching

	// Example: Update biometric verification status
	log.Printf("Face match webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleDemographicVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process demographic verification webhook
	// Called when VIDA Platform finishes demographic verification

	// Example: Update identity verification status
	log.Printf("Demographic verification webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleDigitalSignatureWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process digital signature webhook
	// Called when VIDA Platform finishes creating digital signature

	// Example: Store signed document URL, notify user
	log.Printf("Digital signature webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleDigitalCertificateWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process digital certificate webhook
	// Called when VIDA Platform issues digital certificate

	// Example: Enable digital signing for user, store certificate info
	log.Printf("Digital certificate webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

func (h *Handler) handleIncomeVerificationWebhook(c *gin.Context, webhook models.VIDAWebhook) {
	// Process income verification webhook
	// Called when VIDA Platform finishes income verification

	// Example: Store income data, update user financial profile
	log.Printf("Income verification webhook received: RequestID=%s, Status=%s",
		webhook.RequestID, webhook.Status)
}

// verifyWebhookSignature verifies the webhook signature
func verifyWebhookSignature(bodyBytes []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(bodyBytes)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
