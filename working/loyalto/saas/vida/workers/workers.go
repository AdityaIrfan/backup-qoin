package workers

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"vida/models"
	"vida/rabbitmq"
	"vida/vida"

	"github.com/google/uuid"
)

// StartWorkers starts all RabbitMQ workers
func StartWorkers() error {
	conn, err := rabbitmq.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	// Start all workers
	workers := []struct {
		queueName string
		handler   func([]byte) error
	}{
		{"vida.document.verification", handleDocumentVerification},
		{"vida.ocr.extraction", handleOCRExtraction},
		{"vida.liveness.detection", handleLivenessDetection},
		{"vida.face.match", handleFaceMatch},
		{"vida.demographic.verification", handleDemographicVerification},
		{"vida.digital.signature", handleDigitalSignature},
		{"vida.digital.certificate", handleDigitalCertificate},
		{"vida.income.verification", handleIncomeVerification},
	}

	for _, w := range workers {
		if err := conn.Consume(w.queueName, w.handler); err != nil {
			return fmt.Errorf("failed to start worker for %s: %w", w.queueName, err)
		}
	}

	log.Println("All workers started successfully")
	return nil
}

func handleDocumentVerification(msg []byte) error {
	var req models.DocumentVerificationRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing document verification request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.DocumentVerification(req)
	if err != nil {
		log.Printf("Error processing document verification: %v", err)
		return err
	}

	log.Printf("Document verification completed: %s - Status: %s", req.RequestID, response.Status)

	// Here you would typically save the response to database or publish to another queue
	// For now, we'll just log it
	return nil
}

func handleOCRExtraction(msg []byte) error {
	var req models.OCRDataExtractionRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing OCR extraction request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.OCRDataExtraction(req)
	if err != nil {
		log.Printf("Error processing OCR extraction: %v", err)
		return err
	}

	log.Printf("OCR extraction completed: %s - Status: %s", req.RequestID, response.Status)
	return nil
}

func handleLivenessDetection(msg []byte) error {
	var req models.LivenessDetectionRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing liveness detection request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.LivenessDetection(req)
	if err != nil {
		log.Printf("Error processing liveness detection: %v", err)
		return err
	}

	log.Printf("Liveness detection completed: %s - IsLive: %v", req.RequestID, response.IsLive)
	return nil
}

func handleFaceMatch(msg []byte) error {
	var req models.FaceMatchRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing face match request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.FaceMatch(req)
	if err != nil {
		log.Printf("Error processing face match: %v", err)
		return err
	}

	log.Printf("Face match completed: %s - Match: %v, Similarity: %.2f", req.RequestID, response.Match, response.Similarity)
	return nil
}

func handleDemographicVerification(msg []byte) error {
	var req models.DemographicVerificationRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing demographic verification request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.DemographicVerification(req)
	if err != nil {
		log.Printf("Error processing demographic verification: %v", err)
		return err
	}

	log.Printf("Demographic verification completed: %s - Verified: %v", req.RequestID, response.Verified)
	return nil
}

func handleDigitalSignature(msg []byte) error {
	var req models.DigitalSignatureRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing digital signature request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.DigitalSignature(req)
	if err != nil {
		log.Printf("Error processing digital signature: %v", err)
		return err
	}

	log.Printf("Digital signature completed: %s - Status: %s", req.RequestID, response.Status)
	return nil
}

func handleDigitalCertificate(msg []byte) error {
	var req models.DigitalCertificateRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing digital certificate request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.DigitalCertificate(req)
	if err != nil {
		log.Printf("Error processing digital certificate: %v", err)
		return err
	}

	log.Printf("Digital certificate completed: %s - Certificate ID: %s", req.RequestID, response.CertificateID)
	return nil
}

func handleIncomeVerification(msg []byte) error {
	var req models.IncomeVerificationRequest
	if err := json.Unmarshal(msg, &req); err != nil {
		return fmt.Errorf("failed to unmarshal request: %w", err)
	}

	log.Printf("Processing income verification request: %s", req.RequestID)

	client := vida.NewClient()
	response, err := client.IncomeVerification(req)
	if err != nil {
		log.Printf("Error processing income verification: %v", err)
		return err
	}

	log.Printf("Income verification completed: %s - Verified: %v", req.RequestID, response.Verified)
	return nil
}

// Helper function to publish a message to a queue
func PublishToQueue(queueName string, data interface{}) error {
	conn, err := rabbitmq.GetConnection()
	if err != nil {
		return err
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	return conn.Publish(queueName, jsonData)
}

// Helper function to generate request ID
func GenerateRequestID() string {
	return uuid.New().String()
}

// Helper function to create timestamp
func Now() time.Time {
	return time.Now()
}
