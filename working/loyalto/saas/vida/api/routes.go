package api

import (
	"vida/config"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(handler *Handler) *gin.Engine {
	cfg := config.AppConfig

	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Health check
	router.GET("/health", handler.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Document verification
		v1.POST("/document/verify", handler.DocumentVerification)

		// OCR data extraction
		v1.POST("/ocr/extract", handler.OCRDataExtraction)

		// Liveness detection
		v1.POST("/liveness/detect", handler.LivenessDetection)

		// Face match
		v1.POST("/face/match", handler.FaceMatch)

		// Demographic verification
		v1.POST("/demographic/verify", handler.DemographicVerification)

		// Digital signature
		v1.POST("/signature/create", handler.DigitalSignature)

		// Digital certificate
		v1.POST("/certificate/issue", handler.DigitalCertificate)

		// Income verification
		v1.POST("/income/verify", handler.IncomeVerification)

		// Status check
		v1.GET("/status/:request_id", handler.CheckStatus)
	}

	// Webhooks
	webhooks := router.Group("/webhooks")
	{
		webhooks.POST("/vida", handler.VIDAWebhookHandler)
	}

	return router
}
