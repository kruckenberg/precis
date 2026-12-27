package review

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/kruckenberg/precis/internal/diffparse"
	"github.com/kruckenberg/precis/internal/domain"
	"github.com/kruckenberg/precis/internal/forge"
	"github.com/kruckenberg/precis/internal/issue"
	"github.com/kruckenberg/precis/internal/llm"
)

// Service assembles a ReviewBrief from forge, issue, and LLM providers.
type Service struct {
	Forge  forge.Forge
	Issues issue.Tracker
	LLM    llm.Provider
	Now    func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

// Build resolves the range, parses the diff, and narrates a brief.
func (s *Service) Build(ctx context.Context, spec string) (domain.ReviewBrief, forge.ResolvedRange, error) {
	rng, err := forge.ParseRange(spec)
	if err != nil {
		return domain.ReviewBrief{}, forge.ResolvedRange{}, err
	}
	resolved, err := s.Forge.Resolve(ctx, rng)
	if err != nil {
		return domain.ReviewBrief{}, forge.ResolvedRange{}, err
	}
	raw, err := s.Forge.RawDiff(ctx, resolved)
	if err != nil {
		return domain.ReviewBrief{}, forge.ResolvedRange{}, err
	}
	parsed, err := diffparse.Parse(raw)
	if err != nil {
		return domain.ReviewBrief{}, forge.ResolvedRange{}, fmt.Errorf("parse diff: %w", err)
	}

	var adds, dels int
	for _, f := range parsed.Files {
		adds += f.Additions
		dels += f.Deletions
	}
	meta := domain.Metadata{
		Repo:        resolved.Repo,
		BaseRef:     resolved.BaseRef,
		HeadRef:     resolved.HeadRef,
		BaseSHA:     resolved.BaseSHA,
		HeadSHA:     resolved.HeadSHA,
		Range:       resolved.Spec,
		FileCount:   len(parsed.Files),
		Additions:   adds,
		Deletions:   dels,
		GeneratedAt: s.now(),
	}

	var intent *domain.IssueContext
	if s.Issues != nil {
		intent, err = s.Issues.Lookup(ctx, resolved.Spec)
		if err != nil {
			return domain.ReviewBrief{}, forge.ResolvedRange{}, err
		}
	}

	summary, chapters, diagram, err := s.LLM.Narrate(ctx, llm.BriefRequest{
		Diff: parsed, Metadata: meta, Intent: intent,
	})
	if err != nil {
		return domain.ReviewBrief{}, forge.ResolvedRange{}, err
	}

	brief := domain.ReviewBrief{
		ID:       briefID(resolved),
		Summary:  summary,
		Chapters: chapters,
		Diagram:  diagram,
		Metadata: meta,
		Provider: domain.ProviderInfo{
			Forge:   s.Forge.Name(),
			Issues:  trackerName(s.Issues),
			LLM:     s.LLM.Name(),
			Offline: s.LLM.Offline(),
		},
		Intent: intent,
	}
	return brief, resolved, nil
}

// Context returns surrounding file lines at base or head.
func (s *Service) Context(ctx context.Context, resolved forge.ResolvedRange, path, side string, start, end int) (domain.FileSlice, error) {
	sha := resolved.HeadSHA
	ref := resolved.HeadRef
	if side == "base" {
		sha = resolved.BaseSHA
		ref = resolved.BaseRef
	}
	content, missing, err := s.Forge.FileAt(ctx, sha, path)
	if err != nil {
		return domain.FileSlice{}, err
	}
	if missing {
		return domain.FileSlice{Path: path, Ref: ref, SHA: sha, Missing: true, Lines: []string{}}, nil
	}
	return forge.SliceFile(path, ref, sha, content, start, end), nil
}

// Ask forwards a follow-up question to the configured LLM provider.
func (s *Service) Ask(ctx context.Context, brief domain.ReviewBrief, question string) (domain.Answer, error) {
	return s.LLM.Ask(ctx, llm.AskRequest{Brief: brief, Question: question})
}

func briefID(resolved forge.ResolvedRange) string {
	sum := sha256.Sum256([]byte(resolved.Repo + ":" + resolved.BaseSHA + ":" + resolved.HeadSHA))
	return hex.EncodeToString(sum[:8])
}

func trackerName(t issue.Tracker) string {
	if t == nil {
		return "noop"
	}
	return t.Name()
}
