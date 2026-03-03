package api

import (
	"bytes"
	"databunker-go/config"
	"databunker-go/errors"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type BaseAPI struct {
	Config     *config.Config
	HTTPClient *http.Client
}

// makeRequest makes an HTTP request and handles common error cases
func (b *BaseAPI) makeRequest(method, path string, body, result interface{}) error {
	resp, err := b.doRequest(method, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return b.handleErrorResponse(resp)
	}

	if result != nil {
		err := json.NewDecoder(resp.Body).Decode(&result)
		if err != nil {
			log.Fatal("failed decode: ", err)
		}
	}

	return nil
}

// doRequest performs the actual HTTP request
func (b *BaseAPI) doRequest(method, path string, body interface{}) (*http.Response, error) {
	url := b.Config.BaseURL + path

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Bunker-Token", b.Config.Token)
	req.Header.Set("User-Agent", b.Config.UserAgent)

	if b.Config.Debug {
		fmt.Printf("DEBUG: %s %s\n", method, url)
	}

	resp, err := b.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}

	return resp, nil
}

func (b *BaseAPI) handleErrorResponse(resp *http.Response) error {
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.NewAPIError(resp.StatusCode, "failed to read error response")
	}

	var apiErr struct {
		Message string `json:"message"`
		Details string `json:"details"`
	}

	if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
		return &errors.APIError{
			StatusCode: resp.StatusCode,
			Message:    apiErr.Message,
			Details:    apiErr.Details,
		}
	}

	return errors.NewAPIError(resp.StatusCode, string(bodyBytes))
}
