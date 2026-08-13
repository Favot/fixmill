package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	SentryClientSecret string

	LLMAPIKey  string
	LLMBaseURL string
	LLMModel   string

	GitHubAppID             int64
	GitHubAppInstallationID int64
	GitHubAppKeyPath        string
	GitHubOwner             string
	GitHubRepo              string

	DatabaseURL string

	FixmillDomain string
}

const (
	defaultLLMBaseURL = "https://api.minimax.io/v1"
	defaultLLMModel   = "MiniMax-M3"
)

func Load() (*Config, error) {
	cfg := &Config{
		LLMBaseURL: getenvDefault("MINIMAX_BASE_URL", defaultLLMBaseURL),
		LLMModel:   getenvDefault("MINIMAX_MODEL", defaultLLMModel),
	}

	for _, key := range requiredStringVars {
		if os.Getenv(key) == "" {
			return nil, fmt.Errorf("config: required env var %s is not set", key)
		}
	}
	for _, key := range requiredIntVars {
		if os.Getenv(key) == "" {
			return nil, fmt.Errorf("config: required env var %s is not set", key)
		}
	}

	cfg.SentryClientSecret = os.Getenv("SENTRY_CLIENT_SECRET")
	cfg.LLMAPIKey = os.Getenv("MINIMAX_API_KEY")
	cfg.GitHubAppKeyPath = os.Getenv("GITHUB_APP_KEY_PATH")
	cfg.GitHubOwner = os.Getenv("GITHUB_OWNER")
	cfg.GitHubRepo = os.Getenv("GITHUB_REPO")
	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	cfg.FixmillDomain = os.Getenv("FIXMILL_DOMAIN")

	var err error
	if cfg.GitHubAppID, err = parseInt64("GITHUB_APP_ID"); err != nil {
		return nil, err
	}
	if cfg.GitHubAppInstallationID, err = parseInt64("GITHUB_APP_INSTALLATION_ID"); err != nil {
		return nil, err
	}
	return cfg, nil
}

func getenvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseInt64(key string) (int64, error) {
	n, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("config: env var %s must be an integer: %w", key, err)
	}
	return n, nil
}

var (
	requiredStringVars = []string{
		"SENTRY_CLIENT_SECRET",
		"MINIMAX_API_KEY",
		"GITHUB_APP_KEY_PATH",
		"GITHUB_OWNER",
		"GITHUB_REPO",
		"DATABASE_URL",
		"FIXMILL_DOMAIN",
	}
	requiredIntVars = []string{
		"GITHUB_APP_ID",
		"GITHUB_APP_INSTALLATION_ID",
	}
)