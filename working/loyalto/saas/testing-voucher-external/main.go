package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

// Config structures
type MiddlewareConfig struct {
	IN   EndpointConfig
	OUT  EndpointConfig
	Note NoteConfig
}

type EndpointConfig struct {
	URL      string
	Request  map[string]interface{}
	Response map[string]interface{}
}

type NoteConfig struct {
	Subject           string
	SubjectType       string
	SubjectIdentifier string
	APIKey            string
}

type ActionData struct {
	VoucherCode string `json:"VoucherCode"`
	Quantity    int    `json:"Quantity"`
	UserType    string `json:"UserType"`
	UserValue   string `json:"UserValue"`
}

type APIResponse struct {
	TicketId          string                 `json:"TicketId"`
	Subject           string                 `json:"Subject"`
	SubjectType       string                 `json:"SubjectType"`
	SubjectIdentifier string                 `json:"SubjectIdentifier"`
	Action            string                 `json:"Action"`
	ResourceType      string                 `json:"ResourceType"`
	Resource          string                 `json:"Resource"`
	ResourceId        string                 `json:"ResourceId"`
	Result            map[string]interface{} `json:"Result"`
	Status            string                 `json:"Status"`
	Message           string                 `json:"Message"`
	StatusCode        int                    `json:"StatusCode"`
}

type TestResult struct {
	Success        bool
	Action         string
	Timestamp      string
	IdempotencyKey string
	TicketID       string
	INResponse     APIResponse
	OUTResponse    APIResponse
	RequestBodyIN  map[string]interface{}
	RequestBodyOUT map[string]interface{}
	CurlIN         string
	CurlOUT        string
	Error          string
}

// APITester handles API testing
type APITester struct {
	Config MiddlewareConfig
	Client *http.Client
}

// NewAPITester creates a new API tester instance
func NewAPITester(middlewareFile string) (*APITester, error) {
	config, err := parseMiddlewareFile(middlewareFile)
	if err != nil {
		return nil, err
	}

	return &APITester{
		Config: config,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// parseMiddlewareFile parses the custom middleware file format
func parseMiddlewareFile(filename string) (MiddlewareConfig, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return MiddlewareConfig{}, err
	}

	config := MiddlewareConfig{}
	lines := strings.Split(string(content), "\n")

	currentSection := ""
	currentSubsection := ""
	var jsonBuffer []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}

		// Section headers
		if strings.HasPrefix(trimmed, "- IN:") {
			currentSection = "IN"
			currentSubsection = ""
			continue
		} else if strings.HasPrefix(trimmed, "- OUT:") || trimmed == "OUT:" {
			currentSection = "OUT"
			currentSubsection = ""
			continue
		} else if strings.HasPrefix(trimmed, "note :") {
			currentSection = "note"
			config.Note = parseNotes(string(content))
			continue
		}

		// Subsection headers (url, request, response)
		// But NOT section headers like IN:, OUT:, note:
		sectionHeaders := []string{"IN", "OUT", "note"}
		isSectionHeader := false
		for _, sh := range sectionHeaders {
			if strings.HasPrefix(trimmed, sh+":") || strings.HasPrefix(trimmed, "- "+sh+":") {
				isSectionHeader = true
				break
			}
		}

		if strings.HasSuffix(trimmed, ":") && !isSectionHeader {
			currentSubsection = strings.TrimSuffix(trimmed, ":")
			currentSubsection = strings.TrimSpace(currentSubsection)  // Trim spaces
			if currentSubsection == "request" || currentSubsection == "response" {
				jsonBuffer = []string{}
			}
			continue
		}

		// Handle "url : https://..." format (URL on same line)
		if strings.HasPrefix(trimmed, "url :") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				urlValue := strings.TrimSpace(parts[1])
				if strings.HasPrefix(urlValue, "http") {
					if currentSection == "IN" {
						config.IN.URL = urlValue
					} else if currentSection == "OUT" {
						config.OUT.URL = urlValue
					}
				}
			}
			continue
		}

		// Process content based on subsection
		if currentSection == "IN" || currentSection == "OUT" {
			if currentSubsection == "url" {
				// The line after "url :" should be the URL
				if strings.HasPrefix(trimmed, "http") {
					if currentSection == "IN" {
						config.IN.URL = trimmed
						fmt.Printf("[PARSE] Set IN URL: %s\n", trimmed)
					} else {
						config.OUT.URL = trimmed
						fmt.Printf("[PARSE] Set OUT URL: %s\n", trimmed)
					}
				}
			} else if currentSubsection == "request" || currentSubsection == "response" {
				// Collect JSON lines
				if strings.HasPrefix(trimmed, "{") || len(jsonBuffer) > 0 {
					jsonBuffer = append(jsonBuffer, trimmed)
					jsonStr := strings.Join(jsonBuffer, "\n")

					var data map[string]interface{}
					if err := json.Unmarshal([]byte(jsonStr), &data); err == nil {
						// Successfully parsed JSON
						if currentSection == "IN" {
							if currentSubsection == "request" && config.IN.Request == nil {
								config.IN.Request = data
							} else if currentSubsection == "response" && config.IN.Response == nil {
								config.IN.Response = data
							}
						} else if currentSection == "OUT" {
							if currentSubsection == "request" && config.OUT.Request == nil {
								config.OUT.Request = data
							} else if currentSubsection == "response" && config.OUT.Response == nil {
								config.OUT.Response = data
							}
						}
						jsonBuffer = []string{}
					}
				}
			}
		}
	}

	return config, nil
}

// parseNotes extracts notes from the content
func parseNotes(content string) NoteConfig {
	notes := NoteConfig{
		Subject:           "master",
		SubjectType:       "voucher",
		SubjectIdentifier: "engine",
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- Subject:") && !strings.Contains(trimmed, "SubjectType") {
			notes.Subject = strings.TrimSpace(strings.SplitN(trimmed, ":", 2)[1])
		} else if strings.HasPrefix(trimmed, "- SubjectType:") {
			notes.SubjectType = strings.TrimSpace(strings.SplitN(trimmed, ":", 2)[1])
		} else if strings.HasPrefix(trimmed, "- SubjectIdentifier:") {
			notes.SubjectIdentifier = strings.TrimSpace(strings.SplitN(trimmed, ":", 2)[1])
		} else if strings.Contains(trimmed, "Api-key") && strings.Contains(trimmed, "valuenya") {
			// Extract API key from: valuenya "LONG_KEY_HERE"
			idx := strings.Index(trimmed, "valuenya \"")
			if idx != -1 {
				start := idx + len("valuenya \"")
				// Find the closing quote after start
				rest := trimmed[start:]
				end := strings.Index(rest, "\"")
				if end > 0 && len(rest) > 50 { // API key should be long
					notes.APIKey = rest[:end]
				}
			}
		}
	}

	// Fallback: search for long base64-like string in the file
	if notes.APIKey == "" {
		for _, line := range lines {
			if strings.Contains(line, "c2lnbmF0dXJlX2NyZWF0ZQ==") {
				// Extract the full API key (starts with c2ln... and ends before the closing quote)
				start := strings.Index(line, "c2lnbmF0dXJlX2NyZWF0ZQ==")
				if start != -1 {
					end := strings.Index(line[start:], "\"")
					if end > 100 { // API key is usually quite long
						notes.APIKey = line[start : start+end]
					}
				}
				break
			}
		}
	}

	return notes
}

// loadActionData loads action-specific data from JSON file
func loadActionData(filename string) (map[string]interface{}, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	var jsonLines []string
	inRequest := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.HasPrefix(trimmed, "request :") {
			inRequest = true
			continue
		}
		if inRequest {
			jsonLines = append(jsonLines, trimmed)
		}
	}

	var data map[string]interface{}
	err = json.Unmarshal([]byte(strings.Join(jsonLines, "\n")), &data)
	return data, err
}

// generateIdempotencyKey generates MD5 hash for idempotency
func generateIdempotencyKey(data map[string]interface{}) (string, string) {
	randomID := rand.Intn(10) + 1
	timestamp := time.Now().Format("2006-01-02T15:04:05.000")

	dataJSON, _ := json.Marshal(data)
	hashInput := string(dataJSON) + timestamp + fmt.Sprintf("%d", randomID)

	hash := md5.Sum([]byte(hashInput))
	idempotencyKey := hex.EncodeToString(hash[:])

	fmt.Printf("Idempotency Generation:\n")
	fmt.Printf("  Random ID: %d\n", randomID)
	fmt.Printf("  Timestamp: %s\n", timestamp)
	fmt.Printf("  Idempotency-Key: %s\n\n", idempotencyKey)

	return idempotencyKey, timestamp
}

// replacePlaceholders replaces {{placeholders}} with actual values
func replacePlaceholders(template map[string]interface{}, replacements map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	templateJSON, _ := json.Marshal(template)
	templateStr := string(templateJSON)

	for key, value := range replacements {
		placeholder := "{{" + key + "}}"
		templateStr = strings.ReplaceAll(templateStr, placeholder, value)
	}

	json.Unmarshal([]byte(templateStr), &result)
	return result
}

// apiINRequest executes API IN request
func (t *APITester) apiINRequest(action string, data map[string]interface{}) (map[string]interface{}, APIResponse, string, string, error) {
	fmt.Println("=" + strings.Repeat("=", 59))
	fmt.Printf("STEP 1: API IN REQUEST (%s)\n", action)
	fmt.Println("=" + strings.Repeat("=", 59))

	// Generate idempotency key
	idempotencyKey, timestamp := generateIdempotencyKey(data)

	// Prepare request body
	requestBody := t.Config.IN.Request
	requestBody["Data"] = data
	requestBody = replacePlaceholders(requestBody, map[string]string{
		"Action":            action,
		"Subject":           t.Config.Note.Subject,
		"SubjectType":       t.Config.Note.SubjectType,
		"SubjectIdentifier": t.Config.Note.SubjectIdentifier,
	})

	// Print request
	fmt.Println("Request Headers:")
	apiKeyDisplay := t.Config.Note.APIKey
	if len(apiKeyDisplay) > 50 {
		apiKeyDisplay = apiKeyDisplay[:50] + "..."
	}
	fmt.Printf("  Api-key: %s\n", apiKeyDisplay)
	fmt.Printf("  Idempotency-Key: %s\n", idempotencyKey)
	fmt.Println()
	fmt.Println("Request Body:")
	prettyJSON, _ := json.MarshalIndent(requestBody, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println()

	// Create HTTP request
	bodyBytes, _ := json.Marshal(requestBody)
	req, err := http.NewRequest("POST", t.Config.IN.URL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, APIResponse{}, "", "", err
	}

	req.Header.Set("Api-key", t.Config.Note.APIKey)
	req.Header.Set("Idempotency-Key", idempotencyKey)
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := t.Client.Do(req)
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		return nil, APIResponse{}, "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Failed to read response: %v\n", err)
		return nil, APIResponse{}, "", "", err
	}

	fmt.Printf("Response Status: %d\n", resp.StatusCode)
	fmt.Println("Response Body:")
	var apiResp APIResponse
	json.Unmarshal(body, &apiResp)
	prettyJSON, _ = json.MarshalIndent(apiResp, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println()

	return requestBody, apiResp, idempotencyKey, timestamp, nil
}

// apiOUTRequest executes API OUT request
func (t *APITester) apiOUTRequest(ticketID string) (map[string]interface{}, APIResponse, error) {
	fmt.Println("=" + strings.Repeat("=", 59))
	fmt.Println("STEP 2: API OUT REQUEST")
	fmt.Println("=" + strings.Repeat("=", 59))

	// Prepare request body
	requestBody := t.Config.OUT.Request
	requestBody = replacePlaceholders(requestBody, map[string]string{
		"TicketId":          ticketID,
		"Subject":           t.Config.Note.Subject,
		"SubjectType":       t.Config.Note.SubjectType,
		"SubjectIdentifier": t.Config.Note.SubjectIdentifier,
	})

	// Print request
	fmt.Println("Request Headers:")
	apiKeyDisplay := t.Config.Note.APIKey
	if len(apiKeyDisplay) > 50 {
		apiKeyDisplay = apiKeyDisplay[:50] + "..."
	}
	fmt.Printf("  Api-key: %s\n", apiKeyDisplay)
	fmt.Println()
	fmt.Println("Request Body:")
	prettyJSON, _ := json.MarshalIndent(requestBody, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println()

	// Create HTTP request
	bodyBytes, _ := json.Marshal(requestBody)
	req, err := http.NewRequest("POST", t.Config.OUT.URL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, APIResponse{}, err
	}

	req.Header.Set("Api-key", t.Config.Note.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := t.Client.Do(req)
	if err != nil {
		fmt.Printf("Request failed: %v\n", err)
		return nil, APIResponse{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Failed to read response: %v\n", err)
		return nil, APIResponse{}, err
	}

	fmt.Printf("Response Status: %d\n", resp.StatusCode)
	fmt.Println("Response Body:")
	var apiResp APIResponse
	json.Unmarshal(body, &apiResp)
	prettyJSON, _ = json.MarshalIndent(apiResp, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println()

	return requestBody, apiResp, nil
}

// generateCurlCommands generates curl commands for reference
func (t *APITester) generateCurlCommands(bodyIN, bodyOUT map[string]interface{}, idempotencyKey string) (string, string) {
	fmt.Println("=" + strings.Repeat("=", 59))
	fmt.Println("CURL COMMANDS")
	fmt.Println("=" + strings.Repeat("=", 59))

	jsonIN, _ := json.MarshalIndent(bodyIN, "  ", "  ")
	curlIN := fmt.Sprintf("curl -X POST \"%s\" \\\n  -H \"Api-key: %s\" \\\n  -H \"Idempotency-Key: %s\" \\\n  -H \"Content-Type: application/json\" \\\n  -d '%s'",
		t.Config.IN.URL, t.Config.Note.APIKey, idempotencyKey, string(jsonIN))

	jsonOUT, _ := json.MarshalIndent(bodyOUT, "  ", "  ")
	curlOUT := fmt.Sprintf("curl -X POST \"%s\" \\\n  -H \"Api-key: %s\" \\\n  -H \"Content-Type: application/json\" \\\n  -d '%s'",
		t.Config.OUT.URL, t.Config.Note.APIKey, string(jsonOUT))

	fmt.Println("\nAPI IN Curl:")
	fmt.Println(curlIN)
	fmt.Println("\nAPI OUT Curl:")
	fmt.Println(curlOUT)
	fmt.Println()

	return curlIN, curlOUT
}

// saveReport saves test report to markdown file
func (t *APITester) saveReport(result TestResult, outputFile string) error {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("# API Test Report: %s\n\n", strings.ToUpper(result.Action)))
	buf.WriteString(fmt.Sprintf("**Date:** %s\n\n", result.Timestamp))
	buf.WriteString("---\n\n")

	// Test Summary
	buf.WriteString("## Test Summary\n\n")
	buf.WriteString("| Metric | Value |\n")
	buf.WriteString("|--------|-------|\n")
	buf.WriteString(fmt.Sprintf("| Action | %s |\n", result.Action))
	buf.WriteString(fmt.Sprintf("| TicketId | %s |\n", result.TicketID))
	buf.WriteString(fmt.Sprintf("| Idempotency-Key | %s |\n", result.IdempotencyKey))
	buf.WriteString(fmt.Sprintf("| API IN Status | %s |\n", result.INResponse.Status))
	buf.WriteString(fmt.Sprintf("| API OUT Status | %s |\n", result.OUTResponse.Status))
	if result.Success {
		buf.WriteString("| Test Result | ✅ PASSED |\n\n")
	} else {
		buf.WriteString("| Test Result | ❌ FAILED |\n\n")
	}

	// API IN Details
	buf.WriteString("## API IN Request\n\n")
	buf.WriteString("### Request\n\n")
	buf.WriteString("```json\n")
	prettyJSON, _ := json.MarshalIndent(result.RequestBodyIN, "", "  ")
	buf.Write(prettyJSON)
	buf.WriteString("\n```\n\n")

	buf.WriteString("### Response\n\n")
	buf.WriteString("```json\n")
	prettyJSON, _ = json.MarshalIndent(result.INResponse, "", "  ")
	buf.Write(prettyJSON)
	buf.WriteString("\n```\n\n")

	// API OUT Details
	buf.WriteString("## API OUT Request\n\n")
	buf.WriteString("### Request\n\n")
	buf.WriteString("```json\n")
	prettyJSON, _ = json.MarshalIndent(result.RequestBodyOUT, "", "  ")
	buf.Write(prettyJSON)
	buf.WriteString("\n```\n\n")

	buf.WriteString("### Response\n\n")
	buf.WriteString("```json\n")
	prettyJSON, _ = json.MarshalIndent(result.OUTResponse, "", "  ")
	buf.Write(prettyJSON)
	buf.WriteString("\n```\n\n")

	// Curl Commands
	buf.WriteString("## Curl Commands\n\n")
	buf.WriteString("### API IN\n\n")
	buf.WriteString("```bash\n")
	buf.WriteString(result.CurlIN)
	buf.WriteString("\n```\n\n")

	buf.WriteString("### API OUT\n\n")
	buf.WriteString("```bash\n")
	buf.WriteString(result.CurlOUT)
	buf.WriteString("\n```\n\n")

	// Result Analysis
	buf.WriteString("## Result Analysis\n\n")
	if result.Success {
		buf.WriteString("Transaction completed successfully!\n\n")
		if result.OUTResponse.Result != nil {
			buf.WriteString("### Voucher Details\n\n")
			for key, value := range result.OUTResponse.Result {
				buf.WriteString(fmt.Sprintf("- **%s**: %v\n", key, value))
			}
		}
	} else {
		buf.WriteString(fmt.Sprintf("Transaction failed: %s\n", result.Error))
	}

	return os.WriteFile(outputFile, buf.Bytes(), 0644)
}

// RunTest executes the complete test flow
func (t *APITester) RunTest(action, dataFile, outputFile string) TestResult {
	fmt.Println()
	fmt.Println("*" + strings.Repeat("*", 59))
	fmt.Printf("API TEST: %s\n", strings.ToUpper(action))
	fmt.Println("*" + strings.Repeat("*", 59))
	fmt.Println()

	result := TestResult{
		Action: action,
	}

	// Load action data
	data, err := loadActionData(dataFile)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to load action data: %v", err)
		return result
	}

	// Step 1: API IN
	bodyIN, inResp, idempotencyKey, timestamp, err := t.apiINRequest(action, data)
	if err != nil {
		result.Error = fmt.Sprintf("API IN failed: %v", err)
		return result
	}

	result.IdempotencyKey = idempotencyKey
	result.Timestamp = timestamp
	result.INResponse = inResp
	result.RequestBodyIN = bodyIN

	if inResp.Status != "success" {
		result.Error = "API IN request failed"
		return result
	}

	result.TicketID = inResp.TicketId
	fmt.Printf("TicketId received: %s\n\n", inResp.TicketId)

	// Step 2: API OUT
	bodyOUT, outResp, err := t.apiOUTRequest(inResp.TicketId)
	if err != nil {
		result.Error = fmt.Sprintf("API OUT failed: %v", err)
		return result
	}

	result.OUTResponse = outResp
	result.RequestBodyOUT = bodyOUT

	// Step 3: Generate curl commands
	curlIN, curlOUT := t.generateCurlCommands(bodyIN, bodyOUT, idempotencyKey)
	result.CurlIN = curlIN
	result.CurlOUT = curlOUT

	// Step 4: Test summary
	fmt.Println("=" + strings.Repeat("=", 59))
	fmt.Println("TEST SUMMARY")
	fmt.Println("=" + strings.Repeat("=", 59))
	fmt.Printf("API IN Status: %s\n", inResp.Status)
	fmt.Printf("API OUT Status: %s\n", outResp.Status)
	result.Success = outResp.Status == "success"
	fmt.Printf("Test Result: %s\n\n", map[bool]string{true: "PASSED", false: "FAILED"}[result.Success])

	// Step 5: Save report
	if outputFile != "" {
		if err := t.saveReport(result, outputFile); err != nil {
			log.Printf("Failed to save report: %v", err)
		} else {
			fmt.Printf("Report saved to %s\n", outputFile)
		}
	}

	return result
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <action> <data-file> [output-file]")
		fmt.Println("Example: go run main.go buy-voucher buy.json buy-test_result.md")
		os.Exit(1)
	}

	action := os.Args[1]
	dataFile := os.Args[2]
	outputFile := ""
	if len(os.Args) > 3 {
		outputFile = os.Args[3]
	}

	tester, err := NewAPITester("middleware.json")
	if err != nil {
		log.Fatalf("Failed to initialize tester: %v", err)
	}

	result := tester.RunTest(action, dataFile, outputFile)

	if !result.Success {
		if result.Error != "" {
			fmt.Printf("\nError: %s\n", result.Error)
		}
		os.Exit(1)
	}
}
