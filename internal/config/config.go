package config

import (
	"os"
	"strings"

	"github.com/kruckenberg/precis/internal/llm"
)

// Config selects forge, issue, and LLM providers for work vs home setups.
type Config struct {
	Forge  string     `json:"forge"`
	Issues string     `json:"issues"`
	LLM    llm.Config `json:"llm"`
	Repo   string     `json:"repo"`
}

// Default returns the zero-config local/offline setup.
func Default() Config {
	return Config{
		Forge:  "localgit",
		Issues: "noop",
		LLM:    llm.Config{Provider: llm.ProviderOffline},
		Repo:   ".",
	}
}

// FromEnv overlays PRECIS_* environment variables on Default.
func FromEnv() Config {
	cfg := Default()
	if v := strings.TrimSpace(os.Getenv("PRECIS_FORGE")); v != "" {
		cfg.Forge = v
	}
	if v := strings.TrimSpace(os.Getenv("PRECIS_ISSUES")); v != "" {
		cfg.Issues = v
	}
	if v := strings.TrimSpace(os.Getenv("PRECIS_LLM")); v != "" {
		cfg.LLM.Provider = v
	}
	if v := strings.TrimSpace(os.Getenv("PRECIS_LLM_MODEL")); v != "" {
		cfg.LLM.Model = v
	}
	if v := strings.TrimSpace(os.Getenv("PRECIS_LLM_BASE_URL")); v != "" {
		cfg.LLM.BaseURL = v
	}
	if v := strings.TrimSpace(os.Getenv("PRECIS_REPO")); v != "" {
		cfg.Repo = v
	}
	return cfg
}
