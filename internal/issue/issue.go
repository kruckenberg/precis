package issue

import (
	"context"

	"github.com/kruckenberg/precis/internal/domain"
)

// Tracker fetches intent and surrounding context for a change.
// Jira and GitHub Issues implementations should satisfy this interface.
type Tracker interface {
	Name() string
	Lookup(ctx context.Context, hint string) (*domain.IssueContext, error)
}

// Noop is the default tracker used until a real issue system is configured.
type Noop struct{}

func (Noop) Name() string { return "noop" }

func (Noop) Lookup(context.Context, string) (*domain.IssueContext, error) {
	return nil, nil
}
