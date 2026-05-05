package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultPort               = "8080"
	defaultReadTimeoutSeconds = 10
	defaultWriteTimeoutSecond = 15
	defaultShutdownTimeoutSec = 10
	defaultHTTPClientTimeout  = 10
	defaultTreasuryBaseURL    = "https://api.fiscaldata.treasury.gov/services/api/fiscal_service/v1/accounting/od/rates_of_exchange"
)

type Config struct {
	AppPort           string
	SQLitePath        string
	AuthUser          string
	AuthPassword      string
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	ShutdownTimeout   time.Duration
	HTTPClientTimeout time.Duration
	TreasuryRatesURL  string
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:           getEnv("APP_PORT", defaultPort),
		SQLitePath:        getEnv("SQLITE_DB_PATH", "/tmp/wex.db"),
		AuthUser:          os.Getenv("AUTH_USER"),
		AuthPassword:      os.Getenv("AUTH_PASSWORD"),
		ReadTimeout:       time.Duration(getEnvInt("HTTP_READ_TIMEOUT_SECONDS", defaultReadTimeoutSeconds)) * time.Second,
		WriteTimeout:      time.Duration(getEnvInt("HTTP_WRITE_TIMEOUT_SECONDS", defaultWriteTimeoutSecond)) * time.Second,
		ShutdownTimeout:   time.Duration(getEnvInt("HTTP_SHUTDOWN_TIMEOUT_SECONDS", defaultShutdownTimeoutSec)) * time.Second,
		HTTPClientTimeout: time.Duration(getEnvInt("HTTP_CLIENT_TIMEOUT_SECONDS", defaultHTTPClientTimeout)) * time.Second,
		TreasuryRatesURL:  getEnv("TREASURY_RATES_URL", defaultTreasuryBaseURL),
	}

	if cfg.AuthUser == "" || cfg.AuthPassword == "" {
		return Config{}, fmt.Errorf("AUTH_USER and AUTH_PASSWORD are required")
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
