// Package config loads and validates the environment variables the app needs to run.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	MetaAppID          string
	MetaAppSecret      string
	IGAccessToken      string
	IGAccountID        string
	WebhookVerifyToken string
	DatabaseURL        string
	Port               string
	LogLevel           string
}

func Load() (Config, error) {
	cfg := Config{
		MetaAppID:          os.Getenv("META_APP_ID"),
		MetaAppSecret:      os.Getenv("META_APP_SECRET"),
		IGAccessToken:      os.Getenv("IG_ACCESS_TOKEN"),
		IGAccountID:        os.Getenv("IG_ACCOUNT_ID"),
		WebhookVerifyToken: os.Getenv("WEBHOOK_VERIFY_TOKEN"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		Port:               getOrDefault("PORT", "8080"),
		LogLevel:           getOrDefault("LOG_LEVEL", "info"),
	}

	required := map[string]string{
		"META_APP_ID":          cfg.MetaAppID,
		"META_APP_SECRET":      cfg.MetaAppSecret,
		"IG_ACCESS_TOKEN":      cfg.IGAccessToken,
		"IG_ACCOUNT_ID":        cfg.IGAccountID,
		"WEBHOOK_VERIFY_TOKEN": cfg.WebhookVerifyToken,
		"DATABASE_URL":         cfg.DatabaseURL,
	}
	for name, val := range required {
		if val == "" {
			return Config{}, fmt.Errorf("missing required env var %s", name)
		}
	}

	return cfg, nil
}

func getOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
