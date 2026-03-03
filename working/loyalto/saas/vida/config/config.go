package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// VIDA API Configuration
	VidaAPIBaseURL string
	VidaAPIKey     string
	VidaAPISecret  string

	// RabbitMQ Configuration
	RabbitMQHost     string
	RabbitMQPort     string
	RabbitMQUser     string
	RabbitMQPassword string
	RabbitMQVHost    string

	// Application Configuration
	AppName  string
	AppEnv   string
	Debug    bool
	LogLevel string
	Port     string

	// Redis Configuration
	RedisHost string
	RedisPort string
	RedisDB   string

	// Webhook Configuration
	WebhookSecret string
	WebhookURL    string
}

var AppConfig *Config

func LoadConfig() *Config {
	// Load .env file if it exists
	_ = godotenv.Load()

	config := &Config{
		VidaAPIBaseURL: getEnv("VIDA_API_BASE_URL", "https://api.vida.id"),
		VidaAPIKey:     getEnv("VIDA_API_KEY", ""),
		VidaAPISecret:  getEnv("VIDA_API_SECRET", ""),

		RabbitMQHost:     getEnv("RABBITMQ_HOST", "localhost"),
		RabbitMQPort:     getEnv("RABBITMQ_PORT", "5672"),
		RabbitMQUser:     getEnv("RABBITMQ_USER", "guest"),
		RabbitMQPassword: getEnv("RABBITMQ_PASSWORD", "guest"),
		RabbitMQVHost:    getEnv("RABBITMQ_VHOST", "/"),

		AppName:  getEnv("APP_NAME", "VIDA Identity Platform Integration"),
		AppEnv:   getEnv("APP_ENV", "development"),
		Debug:    getEnv("DEBUG", "true") == "true",
		LogLevel: getEnv("LOG_LEVEL", "INFO"),
		Port:     getEnv("PORT", "8080"),

		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnv("REDIS_PORT", "6379"),
		RedisDB:   getEnv("REDIS_DB", "0"),

		WebhookSecret: getEnv("WEBHOOK_SECRET", ""),
		WebhookURL:    getEnv("WEBHOOK_URL", ""),
	}

	AppConfig = config
	return config
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func init() {
	if AppConfig == nil {
		AppConfig = LoadConfig()
		if AppConfig.VidaAPIKey == "" || AppConfig.VidaAPISecret == "" {
			log.Println("WARNING: VIDA API credentials not set. Please configure VIDA_API_KEY and VIDA_API_SECRET")
		}
	}
}
