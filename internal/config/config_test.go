package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// Ensure no env vars interfere.
	os.Unsetenv("APP_ENV")
	os.Unsetenv("APP_PORT")
	os.Unsetenv("PB_URL")
	os.Unsetenv("PB_DATA_DIR")
	os.Unsetenv("DEFAULT_AI_PROVIDER")
	os.Unsetenv("DEFAULT_AI_MODEL")
	os.Unsetenv("LOG_LEVEL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AppPort != "8080" {
		t.Errorf("AppPort = %q, want %q", cfg.AppPort, "8080")
	}
	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "development")
	}
	if cfg.PBURL != "http://127.0.0.1:8090" {
		t.Errorf("PBURL = %q, want default PocketBase URL", cfg.PBURL)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if !cfg.IsDevelopment() {
		t.Error("IsDevelopment() = false, want true for default env")
	}
	if cfg.Addr() != ":8080" {
		t.Errorf("Addr() = %q, want %q", cfg.Addr(), ":8080")
	}
}

func TestLoadCustomPort(t *testing.T) {
	t.Setenv("APP_PORT", "3000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Addr() != ":3000" {
		t.Errorf("Addr() = %q, want %q", cfg.Addr(), ":3000")
	}
}

func TestLoadInvalidPort(t *testing.T) {
	t.Setenv("APP_PORT", "notanumber")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error for invalid port, got nil")
	}
}

func TestIsDevelopment(t *testing.T) {
	cfg := &Config{AppEnv: "development"}
	if !cfg.IsDevelopment() {
		t.Error("expected IsDevelopment() = true")
	}

	cfg.AppEnv = "production"
	if cfg.IsDevelopment() {
		t.Error("expected IsDevelopment() = false")
	}
}
