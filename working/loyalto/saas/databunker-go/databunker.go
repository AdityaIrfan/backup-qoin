package databunker

import (
	"databunker-go/client"
	"databunker-go/config"
	"databunker-go/types"
)

// Client represents the main databunker client
type Client = client.Client

// Config represents the client configuration
//
//	type Config struct {
//		BaseURL   string
//		Token     string
//		Timeout   time.Duration
//		Retries   int
//		Debug     bool
//	}
type Config = config.Config

// NewClient creates a new databunker client
func NewClient(config *Config) (*Client, error) {
	return client.New(config)
}

// Re-export common types
type (
	User      = types.User
	AppRecord = types.AppRecord
)
