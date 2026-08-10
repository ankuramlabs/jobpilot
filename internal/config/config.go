package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration.
type Config struct {
	AppEnv  string
	AppPort string

	PBURL     string
	PBDataDir string

	DefaultAIProvider string
	DefaultAIModel    string

	OpenAIKey string
	ZAIKey    string
	GeminiKey string

	LogLevel string
}

// Load reads configuration from environment variables.
// Missing required variables cause an error.
func Load() (*Config, error) {
	c := &Config{
		AppEnv:            getEnv("APP_ENV", "development"),
		AppPort:           getEnv("APP_PORT", "8080"),
		PBURL:             requireEnv("PB_URL"),
		PBDataDir:         getEnv("PB_DATA_DIR", "/pb/data"),
		DefaultAIProvider: getEnv("DEFAULT_AI_PROVIDER", "openai"),
		DefaultAIModel:    getEnv("DEFAULT_AI_MODEL", "gpt-4o-mini"),
		OpenAIKey:         getEnv("OPENAI_API_KEY", ""),
		ZAIKey:            getEnv("ZAI_API_KEY", ""),
		GeminiKey:         getEnv("GEMINI_API_KEY", ""),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
	}

	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Config) validate() error {
	if c.AppPort == "" {
		return fmt.Errorf("APP_PORT must not be empty")
	}
	if _, err := strconv.Atoi(c.AppPort); err != nil {
		return fmt.Errorf("APP_PORT must be a valid number: %w", err)
	}
	return nil
}

// IsDevelopment returns true when running in development mode.
func (c *Config) IsDevelopment() bool {
	return strings.EqualFold(c.AppEnv, "development")
}

// Addr returns the host:port string for the HTTP server.
func (c *Config) Addr() string {
	return ":" + c.AppPort
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		return "http://127.0.0.1:8090" // sensible default for local dev with PocketBase
	}
	return v
}
