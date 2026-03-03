package client

import (
	"bytes"
	"databunker-go/api"
	"databunker-go/config"
	"databunker-go/errors"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	config     *config.Config
	httpClient *http.Client

	// API modules
	Users     *api.UsersAPI
	AppRecord *api.AppRecordAPI
}

// New creates a new Databunker client
func New(cfg *config.Config) (*Client, error) {
	if cfg == nil {
		cfg = config.DefaultConfig()
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	httpClient := &http.Client{
		Timeout: cfg.Timeout,
	}

	baseAPI := &api.BaseAPI{
		Config:     cfg,
		HTTPClient: httpClient,
	}

	client := &Client{
		config:     cfg,
		httpClient: httpClient,
		Users:      api.NewUsersAPI(baseAPI),
		AppRecord:  api.NewAppRecordAPI(baseAPI),
	}

	return client, nil
}

// Close close the client and cleans up resources
func (c *Client) Close() error {
	// Cleanup if needed
	return nil
}

// SetDebug enables or disables debug mode
func (c *Client) SetDebug(debug bool) {
	c.config.Debug = debug
}

// Ping tests the connection to Databunker
func (c *Client) Ping() error {
	resp, err := c.makeRequest(http.MethodGet, "/v1/status", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.NewAPIError(resp.StatusCode, "ping failed")
	}

	return nil
}

// makeRequest makes an HTTP request to the DataBunker API
func (c *Client) makeRequest(method, path string, body interface{}) (*http.Response, error) {
	url := c.config.BaseURL + path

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
	req.Header.Set("X-Bunker-Token", c.config.Token)
	req.Header.Set("User-Agent", c.config.UserAgent)

	if c.config.Debug {
		fmt.Printf("DEBUG: %s %s\n", method, url)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}

	return resp, nil
}
