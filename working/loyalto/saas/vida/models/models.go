package models

import (
	"time"
)

// DocumentVerificationRequest represents a request for document verification
type DocumentVerificationRequest struct {
	RequestID     string    `json:"request_id"`
	UserID        string    `json:"user_id"`
	DocumentType  string    `json:"document_type"`  // KTP, Passport, etc.
	DocumentImage string    `json:"document_image"` // Base64 encoded image
	CreatedAt     time.Time `json:"created_at"`
}

// OCRDataExtractionRequest represents a request for OCR data extraction
type OCRDataExtractionRequest struct {
	RequestID     string    `json:"request_id"`
	UserID        string    `json:"user_id"`
	DocumentType  string    `json:"document_type"`
	DocumentImage string    `json:"document_image"` // Base64 encoded image
	CreatedAt     time.Time `json:"created_at"`
}

// LivenessDetectionRequest represents a request for liveness detection
type LivenessDetectionRequest struct {
	RequestID   string    `json:"request_id"`
	UserID      string    `json:"user_id"`
	VideoURL    string    `json:"video_url,omitempty"`
	VideoBase64 string    `json:"video_base64,omitempty"` // Base64 encoded video
	CreatedAt   time.Time `json:"created_at"`
}

// FaceMatchRequest represents a request for face matching
type FaceMatchRequest struct {
	RequestID      string    `json:"request_id"`
	UserID         string    `json:"user_id"`
	ReferenceImage string    `json:"reference_image"` // Base64 encoded image
	CompareImage   string    `json:"compare_image"`   // Base64 encoded image
	CreatedAt      time.Time `json:"created_at"`
}

// DemographicVerificationRequest represents a request for demographic verification
type DemographicVerificationRequest struct {
	RequestID    string    `json:"request_id"`
	UserID       string    `json:"user_id"`
	NIK          string    `json:"nik,omitempty"`           // Indonesian ID number
	FullName     string    `json:"full_name,omitempty"`     // Full name
	DateOfBirth  string    `json:"date_of_birth,omitempty"` // Format: YYYY-MM-DD
	PlaceOfBirth string    `json:"place_of_birth,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// DigitalSignatureRequest represents a request for digital signature
type DigitalSignatureRequest struct {
	RequestID    string    `json:"request_id"`
	UserID       string    `json:"user_id"`
	DocumentHash string    `json:"document_hash"` // SHA256 hash of the document
	DocumentType string    `json:"document_type"` // PDF, DOCX, etc.
	CreatedAt    time.Time `json:"created_at"`
}

// DigitalCertificateRequest represents a request for digital certificate
type DigitalCertificateRequest struct {
	RequestID string    `json:"request_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// IncomeVerificationRequest represents a request for income verification
type IncomeVerificationRequest struct {
	RequestID     string    `json:"request_id"`
	UserID        string    `json:"user_id"`
	DocumentType  string    `json:"document_type"`  // Payslip, Bank Statement, etc.
	DocumentImage string    `json:"document_image"` // Base64 encoded image
	CreatedAt     time.Time `json:"created_at"`
}

// VIDA API Response Models
type VIDAResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

type DocumentVerificationResponse struct {
	RequestID   string    `json:"request_id"`
	Status      string    `json:"status"` // pending, verified, rejected
	Verified    bool      `json:"verified"`
	Confidence  float64   `json:"confidence,omitempty"`
	Details     string    `json:"details,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`
}

type OCRDataExtractionResponse struct {
	RequestID     string                 `json:"request_id"`
	Status        string                 `json:"status"`
	ExtractedData map[string]interface{} `json:"extracted_data"`
	Confidence    float64                `json:"confidence,omitempty"`
	ProcessedAt   time.Time              `json:"processed_at"`
}

type LivenessDetectionResponse struct {
	RequestID   string    `json:"request_id"`
	Status      string    `json:"status"`
	IsLive      bool      `json:"is_live"`
	Confidence  float64   `json:"confidence,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`
}

type FaceMatchResponse struct {
	RequestID   string    `json:"request_id"`
	Status      string    `json:"status"`
	Match       bool      `json:"match"`
	Confidence  float64   `json:"confidence,omitempty"`
	Similarity  float64   `json:"similarity,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`
}

type DemographicVerificationResponse struct {
	RequestID   string                 `json:"request_id"`
	Status      string                 `json:"status"`
	Verified    bool                   `json:"verified"`
	Data        map[string]interface{} `json:"data,omitempty"`
	ProcessedAt time.Time              `json:"processed_at"`
}

type DigitalSignatureResponse struct {
	RequestID     string    `json:"request_id"`
	Status        string    `json:"status"`
	SignatureHash string    `json:"signature_hash,omitempty"`
	SignedDocURL  string    `json:"signed_doc_url,omitempty"`
	ProcessedAt   time.Time `json:"processed_at"`
}

type DigitalCertificateResponse struct {
	RequestID      string    `json:"request_id"`
	Status         string    `json:"status"`
	CertificateID  string    `json:"certificate_id,omitempty"`
	CertificateURL string    `json:"certificate_url,omitempty"`
	ExpiresAt      time.Time `json:"expires_at,omitempty"`
	ProcessedAt    time.Time `json:"processed_at"`
}

type IncomeVerificationResponse struct {
	RequestID   string                 `json:"request_id"`
	Status      string                 `json:"status"`
	Verified    bool                   `json:"verified"`
	IncomeData  map[string]interface{} `json:"income_data,omitempty"`
	Confidence  float64                `json:"confidence,omitempty"`
	ProcessedAt time.Time              `json:"processed_at"`
}

// Webhook payload from VIDA
type VIDAWebhook struct {
	EventType string      `json:"event_type"`
	RequestID string      `json:"request_id"`
	Status    string      `json:"status"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}
