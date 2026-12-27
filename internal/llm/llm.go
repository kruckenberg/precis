package llm

import (
	"context"

	"github.com/kruckenberg/precis/internal/domain"
)

// BriefRequest is the structured input used to narrate a diff.
type BriefRequest struct {
	Diff     domain.Diff
	Metadata domain.Metadata
	Intent   *domain.IssueContext
}

// AskRequest is a follow-up question about an already generated brief.
type AskRequest struct {
	Brief    domain.ReviewBrief
	Question string
}

// Provider generates narrative briefs and answers follow-up questions.
// Anthropic, OpenAI-compatible, and local CLI providers should implement this.
type Provider interface {
	Name() string
	Offline() bool
	Narrate(ctx context.Context, req BriefRequest) (summary string, chapters []domain.Chapter, diagram domain.Diagram, err error)
	Ask(ctx context.Context, req AskRequest) (domain.Answer, error)
}

// Config is the config-driven selector for an LLM backend.
type Config struct {
	Provider string            `json:"provider" yaml:"provider"`
	Model    string            `json:"model,omitempty" yaml:"model,omitempty"`
	BaseURL  string            `json:"baseUrl,omitempty" yaml:"baseUrl,omitempty"`
	APIKey   string            `json:"-" yaml:"apiKey,omitempty"`
	Command  string            `json:"command,omitempty" yaml:"command,omitempty"`
	Extra    map[string]string `json:"extra,omitempty" yaml:"extra,omitempty"`
}

const (
	ProviderOffline   = "offline"
	ProviderAnthropic = "anthropic"
	ProviderOpenAI    = "openai"
	ProviderCLI       = "cli"
)
