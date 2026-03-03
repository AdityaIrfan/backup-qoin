package api

import (
	"net/http"
	"time"

	"vida/models"
	"vida/workers"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	// Add any dependencies here (database, cache, etc.)
}

func NewHandler() *Handler {
	return &Handler{}
}

// DocumentVerification handles document verification requests
func (h *Handler) DocumentVerification(c *gin.Context) {
	var req models.DocumentVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.document.verification", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Document verification request has been queued",
	})
}

// OCRDataExtraction handles OCR data extraction requests
func (h *Handler) OCRDataExtraction(c *gin.Context) {
	var req models.OCRDataExtractionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.ocr.extraction", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "OCR extraction request has been queued",
	})
}

// LivenessDetection handles liveness detection requests
func (h *Handler) LivenessDetection(c *gin.Context) {
	var req models.LivenessDetectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.liveness.detection", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Liveness detection request has been queued",
	})
}

// FaceMatch handles face matching requests
func (h *Handler) FaceMatch(c *gin.Context) {
	var req models.FaceMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.face.match", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Face match request has been queued",
	})
}

// DemographicVerification handles demographic verification requests
func (h *Handler) DemographicVerification(c *gin.Context) {
	var req models.DemographicVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.demographic.verification", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Demographic verification request has been queued",
	})
}

// DigitalSignature handles digital signature requests
func (h *Handler) DigitalSignature(c *gin.Context) {
	var req models.DigitalSignatureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.digital.signature", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Digital signature request has been queued",
	})
}

// DigitalCertificate handles digital certificate requests
func (h *Handler) DigitalCertificate(c *gin.Context) {
	var req models.DigitalCertificateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.digital.certificate", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Digital certificate request has been queued",
	})
}

// IncomeVerification handles income verification requests
func (h *Handler) IncomeVerification(c *gin.Context) {
	var req models.IncomeVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RequestID == "" {
		req.RequestID = workers.GenerateRequestID()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = workers.Now()
	}

	if err := workers.PublishToQueue("vida.income.verification", req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue request"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"request_id": req.RequestID,
		"status":     "queued",
		"message":    "Income verification request has been queued",
	})
}

// CheckStatus checks the status of a request
func (h *Handler) CheckStatus(c *gin.Context) {
	requestID := c.Param("request_id")
	if requestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request_id is required"})
		return
	}

	// In a real implementation, you would check the status from your database
	// For now, we'll return a placeholder response
	c.JSON(http.StatusOK, gin.H{
		"request_id": requestID,
		"status":     "processing",
		"message":    "Status check endpoint - implement database lookup",
	})
}

// HealthCheck returns the health status of the service
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "VIDA Identity Platform Integration",
		"time":    time.Now().Unix(),
	})
}
