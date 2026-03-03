package config

import (
	"databunker-go/errors"
	"time"
)

type Config struct {
	BaseURL   string
	Token     string
	Timeout   time.Duration
	Retries   int
	Debug     bool
	UserAgent string
}

func DefaultConfig() *Config {
	return &Config{
		BaseURL:   "https://localhost:3000",
		Timeout:   30 * time.Second,
		Retries:   3,
		Debug:     false,
		UserAgent: "databunker-go/1.0.0",
		Token:     "DEMO",
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.BaseURL == "" {
		return errors.ErrInvalidBaseURL
	}
	if c.Token == "" {
		return errors.ErrInvalidToken
	}
	return nil
}
