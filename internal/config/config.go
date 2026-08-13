// Package config loads fixmill's runtime configuration from environment
// variables into a single typed Config struct.
//
// Loading is a pure function (Load reads os.Getenv, returns a value).
// The caller — typically main() or serve's RunE — decides what to do
// with the error: log and exit, or surface to the user. There is no
// package-level mutable state; tests construct fresh configs in isolation
// via t.Setenv.
//
// Required variables fail fast at startup with an error that names the
// missing key. Optional variables get sensible defaults from the spec.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config is the complete runtime configuration for fixmill.
//
// Field names track the env var they come from, minus the prefix and in
// CamelCase. The spec's Deployment section is the source of truth for
// which vars exist and which are required.
type Config struct {
	// Sentry webhook ingest.
	SentryClientSecret string

	// LLM provider (audit). BaseURL and Model have spec-defined defaults.
	LLMAPIKey  string
	LLMBaseURL string
	LLMModel   string

	// GitHub App identity (issue filing).
	GitHubAppID             int64
	GitHubAppInstallationID int64
	GitHubAppKeyPath        string
	GitHubOwner             string
	GitHubRepo              string

	// Postgres (River job queue).
	DatabaseURL string

	// Public ingress — used to build Sentry links in audit output.
	FixmillDomain string
}

// Spec-defined defaults for optional variables. Centralised so a future
// "print config for diagnostics" command can reference them too.
const (
	defaultLLMBaseURL = "https://api.minimax.io/v1"
	defaultLLMModel   = "MiniMax-M3"
)

// Load reads the process environment and returns a fully populated Config.
// It returns the first error encountered, with the offending variable
// named in the message — the caller's startup error is actionable.
//
// Loading is two-phase so error messages always reflect the operator's
// first mistake:
//
//  1. Presence: every required var must be set. First missing wins.
//  2. Parse: with presence guaranteed, parse failures on int vars are
//     genuine "the value is malformed", not "the value is empty".
//
// Without this split, a missing GITHUB_APP_INSTALLATION_ID gets shadowed
// by GITHUB_APP_ID failing to parse the dummy value the caller set for
// unrelated required vars in tests — same hazard in real ops where
// multiple vars are typically sourced from the same env file.
func Load() (*Config, error) {
	cfg := &Config{
		LLMBaseURL: getenvDefault("MINIMAX_BASE_URL", defaultLLMBaseURL),
		LLMModel:   getenvDefault("MINIMAX_MODEL", defaultLLMModel),
	}

	// Phase 1: presence.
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

	// Phase 2: populate. Safe to read os.Getenv without checks now.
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

// Single source of truth for which env vars are required. Used by Load
// to drive the presence phase and by future tooling (config dump, docs
// generation) to stay in sync.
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