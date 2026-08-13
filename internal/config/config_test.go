package config

import (
	"strings"
	"testing"
)

// TestLoad_AllRequiredVarsSet_PopulatesEveryField is the happy path.
// It sets every required env var to a recognisable dummy, calls Load,
// and asserts the Config mirrors what was set. Defaults for optional
// vars are verified separately.
func TestLoad_AllRequiredVarsSet_PopulatesEveryField(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() with all required vars set: %v", err)
	}

	checks := []struct {
		field string
		got   string
		want  string
	}{
		{"SentryClientSecret", cfg.SentryClientSecret, "sentry-secret"},
		{"LLMAPIKey", cfg.LLMAPIKey, "llm-key"},
		{"GitHubAppKeyPath", cfg.GitHubAppKeyPath, "/etc/fixmill/key.pem"},
		{"GitHubOwner", cfg.GitHubOwner, "acme"},
		{"GitHubRepo", cfg.GitHubRepo, "widgets"},
		{"DatabaseURL", cfg.DatabaseURL, "postgres://localhost/fixmill"},
		{"FixmillDomain", cfg.FixmillDomain, "fixmill.example.com"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.field, c.got, c.want)
		}
	}
	if cfg.GitHubAppID != 12345 {
		t.Errorf("GitHubAppID = %d, want 12345", cfg.GitHubAppID)
	}
	if cfg.GitHubAppInstallationID != 67890 {
		t.Errorf("GitHubAppInstallationID = %d, want 67890", cfg.GitHubAppInstallationID)
	}
}

// TestLoad_DefaultsAppliedForOptionalVars asserts the spec-defined
// defaults for MINIMAX_BASE_URL and MINIMAX_MODEL fire when the
// variables are unset.
func TestLoad_DefaultsAppliedForOptionalVars(t *testing.T) {
	setRequiredEnv(t)
	// Explicitly unset optionals in case the host env has them.
	t.Setenv("MINIMAX_BASE_URL", "")
	t.Setenv("MINIMAX_MODEL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if cfg.LLMBaseURL != defaultLLMBaseURL {
		t.Errorf("LLMBaseURL = %q, want default %q", cfg.LLMBaseURL, defaultLLMBaseURL)
	}
	if cfg.LLMModel != defaultLLMModel {
		t.Errorf("LLMModel = %q, want default %q", cfg.LLMModel, defaultLLMModel)
	}
}

// TestLoad_OptionalOverrideTakesPrecedence asserts that when the user
// does set an optional variable, the override wins over the default.
func TestLoad_OptionalOverrideTakesPrecedence(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("MINIMAX_BASE_URL", "https://custom.example/v1")
	t.Setenv("MINIMAX_MODEL", "custom-model")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if cfg.LLMBaseURL != "https://custom.example/v1" {
		t.Errorf("LLMBaseURL = %q, want custom override", cfg.LLMBaseURL)
	}
	if cfg.LLMModel != "custom-model" {
		t.Errorf("LLMModel = %q, want custom override", cfg.LLMModel)
	}
}

// TestLoad_MissingRequiredVar_ErrorsWithVarName is the core contract
// from #11's acceptance criteria: a missing required var must produce
// an error that names the var, so the operator can fix it.
//
// Table-driven so we cover every required key in one test.
func TestLoad_MissingRequiredVar_ErrorsWithVarName(t *testing.T) {
	required := []string{
		"SENTRY_CLIENT_SECRET",
		"MINIMAX_API_KEY",
		"GITHUB_APP_KEY_PATH",
		"GITHUB_OWNER",
		"GITHUB_REPO",
		"DATABASE_URL",
		"FIXMILL_DOMAIN",
		"GITHUB_APP_ID",
		"GITHUB_APP_INSTALLATION_ID",
	}
	for _, key := range required {
		t.Run(key, func(t *testing.T) {
			// Start from a clean slate: every required var empty.
			for _, k := range required {
				t.Setenv(k, "")
			}
			// Set all except the one under test.
			for _, k := range required {
				if k != key {
					t.Setenv(k, "dummy")
				}
			}

			_, err := Load()
			if err == nil {
				t.Fatalf("expected Load() to fail when %s is unset", key)
			}
			if !strings.Contains(err.Error(), key) {
				t.Errorf("error must name missing var %q, got: %v", key, err)
			}
		})
	}
}

// TestLoad_NonIntegerGitHubAppID_Errors is the most common operator
// mistake after "forgot to set it": setting GITHUB_APP_ID to the App's
// display name or a slug instead of the numeric ID. The error must
// surface the parse failure.
func TestLoad_NonIntegerGitHubAppID_Errors(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("GITHUB_APP_ID", "not-a-number")

	_, err := Load()
	if err == nil {
		t.Fatal("expected Load() to fail on non-integer GITHUB_APP_ID")
	}
	if !strings.Contains(err.Error(), "GITHUB_APP_ID") {
		t.Errorf("error must name GITHUB_APP_ID, got: %v", err)
	}
}

// setRequiredEnv sets every required env var to a recognisable dummy
// value. t.Setenv auto-restores on test cleanup.
func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("SENTRY_CLIENT_SECRET", "sentry-secret")
	t.Setenv("MINIMAX_API_KEY", "llm-key")
	t.Setenv("GITHUB_APP_KEY_PATH", "/etc/fixmill/key.pem")
	t.Setenv("GITHUB_OWNER", "acme")
	t.Setenv("GITHUB_REPO", "widgets")
	t.Setenv("DATABASE_URL", "postgres://localhost/fixmill")
	t.Setenv("FIXMILL_DOMAIN", "fixmill.example.com")
	t.Setenv("GITHUB_APP_ID", "12345")
	t.Setenv("GITHUB_APP_INSTALLATION_ID", "67890")
}