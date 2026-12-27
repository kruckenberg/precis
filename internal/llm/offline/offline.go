package offline

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
	"unicode"

	"github.com/kruckenberg/precis/internal/domain"
	"github.com/kruckenberg/precis/internal/llm"
)

// Analyzer is a deterministic, zero-network LLMProvider used in CI and offline review.
type Analyzer struct{}

func New() *Analyzer { return &Analyzer{} }

func (a *Analyzer) Name() string  { return llm.ProviderOffline }
func (a *Analyzer) Offline() bool { return true }

func (a *Analyzer) Narrate(_ context.Context, req llm.BriefRequest) (string, []domain.Chapter, domain.Diagram, error) {
	groups := groupFiles(req.Diff.Files)
	chapters := make([]domain.Chapter, 0, len(groups))
	for i, g := range groups {
		chapters = append(chapters, buildChapter(i+1, g))
	}
	summary := buildSummary(req, chapters)
	diagram := buildDiagram(groups)
	return summary, chapters, diagram, nil
}

func (a *Analyzer) Ask(_ context.Context, req llm.AskRequest) (domain.Answer, error) {
	q := strings.ToLower(strings.TrimSpace(req.Question))
	if q == "" {
		return domain.Answer{}, fmt.Errorf("question is required")
	}

	var b strings.Builder
	b.WriteString("Offline analyzer (no LLM). ")

	switch {
	case containsAny(q, "risk", "tradeoff", "trade-off", "concern"):
		b.WriteString("Noted risks and tradeoffs:\n")
		wrote := false
		for _, ch := range req.Brief.Chapters {
			for _, risk := range ch.Risks {
				fmt.Fprintf(&b, "- [%s] %s: %s\n", risk.Severity, ch.Title, risk.Text)
				wrote = true
			}
		}
		if !wrote {
			b.WriteString("- No heuristic risks were flagged for this diff.\n")
		}
	case containsAny(q, "why", "rationale", "intent"):
		b.WriteString("Chapter rationales:\n")
		for _, ch := range req.Brief.Chapters {
			fmt.Fprintf(&b, "- %s: %s\n", ch.Title, ch.Rationale)
		}
		if req.Brief.Intent != nil {
			fmt.Fprintf(&b, "Linked intent: %s %s\n", req.Brief.Intent.Key, req.Brief.Intent.Title)
		} else {
			b.WriteString("No issue-tracker intent is attached; configure an IssueTracker to pull ticket context.\n")
		}
	case containsAny(q, "diagram", "flow", "component"):
		b.WriteString("Changed components:\n")
		b.WriteString(req.Brief.Diagram.Source)
	default:
		matched := matchChapters(req.Brief, q)
		if len(matched) == 0 {
			fmt.Fprintf(&b, "Summary: %s\n", req.Brief.Summary)
			b.WriteString("Ask about risks, rationale, a chapter title, or a file path for a narrower answer.")
		} else {
			for _, ch := range matched {
				fmt.Fprintf(&b, "%s — %s\n", ch.Title, ch.Rationale)
				for _, h := range ch.Hunks {
					fmt.Fprintf(&b, "  %s %s (%s)\n", h.Status, h.Path, h.ID)
				}
			}
		}
	}

	return domain.Answer{Text: strings.TrimSpace(b.String()), Provider: a.Name(), Offline: true}, nil
}

type group struct {
	Key   string
	Title string
	Rank  int
	Files []domain.FileDiff
}

func groupFiles(files []domain.FileDiff) []group {
	byKey := map[string]*group{}
	for _, f := range files {
		key, title, rank := classify(f.Path)
		g, ok := byKey[key]
		if !ok {
			g = &group{Key: key, Title: title, Rank: rank}
			byKey[key] = g
		}
		g.Files = append(g.Files, f)
	}
	out := make([]group, 0, len(byKey))
	for _, g := range byKey {
		sort.Slice(g.Files, func(i, j int) bool { return g.Files[i].Path < g.Files[j].Path })
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rank != out[j].Rank {
			return out[i].Rank < out[j].Rank
		}
		return out[i].Key < out[j].Key
	})
	return out
}

func classify(filePath string) (key, title string, rank int) {
	p := path.Clean(filePath)
	base := path.Base(p)
	dir := path.Dir(p)

	switch {
	case strings.HasPrefix(p, "docs/") || strings.HasSuffix(base, ".md") && dir == ".":
		return "docs", "Intent and documentation", 10
	case dir == "cmd" || strings.HasPrefix(p, "cmd/"):
		return "cmd", "CLI entrypoint", 40
	case strings.HasPrefix(p, "internal/domain"):
		return "internal/domain", "Domain model", 20
	case strings.HasPrefix(p, "internal/"):
		parts := strings.Split(p, "/")
		if len(parts) >= 2 {
			key = parts[0] + "/" + parts[1]
			return key, "Core: " + parts[1], 30
		}
	case p == "web" || strings.HasPrefix(p, "web/"):
		return "web", "Review UI", 50
	case isTestPath(p):
		return "tests", "Tests and fixtures", 70
	case isTooling(p, base):
		return "tooling", "Build, CI, and config", 60
	}

	if dir == "." {
		return "root", "Repository root", 55
	}
	top := strings.Split(p, "/")[0]
	return top, "Component: " + top, 45
}

func isTestPath(p string) bool {
	return strings.Contains(p, "/testdata/") || strings.HasSuffix(p, "_test.go") || strings.Contains(p, ".test.") || strings.HasPrefix(p, "testdata/")
}

func isTooling(p, base string) bool {
	switch base {
	case "Makefile", "go.mod", "go.sum", "package.json", "package-lock.json", "Dockerfile":
		return true
	}
	return strings.HasPrefix(p, ".github/") || strings.HasPrefix(base, ".") || strings.HasSuffix(base, ".yml") || strings.HasSuffix(base, ".yaml")
}

func buildChapter(n int, g group) domain.Chapter {
	var hunks []domain.Hunk
	var adds, dels int
	paths := make([]string, 0, len(g.Files))
	for _, f := range g.Files {
		paths = append(paths, f.Path)
		adds += f.Additions
		dels += f.Deletions
		if f.Binary {
			hunks = append(hunks, domain.Hunk{
				ID:     fmt.Sprintf("%s-binary", sanitizeID(f.Path)),
				Path:   f.Path,
				Status: f.Status,
				Header: "binary file",
			})
			continue
		}
		hunks = append(hunks, f.Hunks...)
	}
	ids := make([]string, len(hunks))
	for i, h := range hunks {
		ids[i] = h.ID
	}
	return domain.Chapter{
		ID:        fmt.Sprintf("ch%d", n),
		Title:     g.Title,
		Rationale: chapterRationale(g, paths, adds, dels),
		Risks:     chapterRisks(g),
		HunkIDs:   ids,
		Hunks:     hunks,
	}
}

func chapterRationale(g group, paths []string, adds, dels int) string {
	return fmt.Sprintf(
		"These %d file(s) change together in %s (+%d/−%d). Reading them as one step keeps the surrounding design intent intact instead of walking the alphabetical file list. Paths: %s.",
		len(paths), g.Key, adds, dels, strings.Join(paths, ", "),
	)
}

func chapterRisks(g group) []domain.RiskNote {
	var risks []domain.RiskNote
	var adds, dels int
	for _, f := range g.Files {
		adds += f.Additions
		dels += f.Deletions
		if f.Status == domain.StatusDeleted {
			risks = append(risks, domain.RiskNote{Severity: "medium", Text: fmt.Sprintf("%s is deleted; confirm callers and docs no longer depend on it.", f.Path)})
		}
		if f.Binary {
			risks = append(risks, domain.RiskNote{Severity: "low", Text: fmt.Sprintf("%s is a binary change and cannot be reviewed as text.", f.Path)})
		}
		if f.Status == domain.StatusRenamed {
			risks = append(risks, domain.RiskNote{Severity: "low", Text: fmt.Sprintf("%s was renamed from %s; check import paths and bookmarks.", f.Path, f.OldPath)})
		}
	}
	if dels > adds && dels >= 20 {
		risks = append(risks, domain.RiskNote{Severity: "medium", Text: "This chapter deletes more than it adds; look for lost behavior, not just cleanup."})
	}
	if adds+dels >= 200 {
		risks = append(risks, domain.RiskNote{Severity: "medium", Text: "Large chapter: review the narrative first, then sample the highest-churn hunks."})
	}
	if g.Key == "tooling" {
		risks = append(risks, domain.RiskNote{Severity: "low", Text: "Tooling changes can alter CI or local guardrails; verify make check still encodes the intended invariants."})
	}
	if len(risks) == 0 {
		risks = append(risks, domain.RiskNote{Severity: "low", Text: "No automated risk flags. Still check whether this chapter's abstraction matches the rest of the change."})
	}
	return risks
}

func buildSummary(req llm.BriefRequest, chapters []domain.Chapter) string {
	meta := req.Metadata
	var b strings.Builder
	fmt.Fprintf(&b, "This change compares %s (%s) to %s (%s): %d file(s), +%d/−%d, told as %d chapter(s) rather than an alphabetical diff.",
		meta.BaseRef, shortSHA(meta.BaseSHA), meta.HeadRef, shortSHA(meta.HeadSHA), meta.FileCount, meta.Additions, meta.Deletions, len(chapters))
	if req.Intent != nil && req.Intent.Title != "" {
		fmt.Fprintf(&b, " Stated intent: %s.", req.Intent.Title)
	} else {
		b.WriteString(" No issue-tracker intent was attached, so the narrative is inferred from paths and hunk shape.")
	}
	if len(chapters) > 0 {
		titles := make([]string, len(chapters))
		for i, ch := range chapters {
			titles[i] = ch.Title
		}
		fmt.Fprintf(&b, " Story order: %s.", strings.Join(titles, " → "))
	}
	return b.String()
}

func buildDiagram(groups []group) domain.Diagram {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	b.WriteString("  diff[\"Flat git diff\"] --> brief[\"Review brief\"]\n")
	if len(groups) == 0 {
		b.WriteString("  brief --> empty[\"No file changes\"]\n")
		return domain.Diagram{Format: "mermaid", Source: b.String()}
	}
	prev := "brief"
	for i, g := range groups {
		id := fmt.Sprintf("c%d", i+1)
		label := mermaidLabel(g.Title)
		fmt.Fprintf(&b, "  %s[\"%s\"]\n", id, label)
		fmt.Fprintf(&b, "  %s --> %s\n", prev, id)
		prev = id
	}
	return domain.Diagram{Format: "mermaid", Source: b.String()}
}

func mermaidLabel(s string) string {
	s = strings.ReplaceAll(s, "\"", "'")
	return s
}

func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func shortSHA(sha string) string {
	if len(sha) > 8 {
		return sha[:8]
	}
	return sha
}

func containsAny(q string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(q, w) {
			return true
		}
	}
	return false
}

func matchChapters(brief domain.ReviewBrief, q string) []domain.Chapter {
	var out []domain.Chapter
	for _, ch := range brief.Chapters {
		if strings.Contains(strings.ToLower(ch.Title), q) || strings.Contains(strings.ToLower(ch.Rationale), q) {
			out = append(out, ch)
			continue
		}
		for _, h := range ch.Hunks {
			if strings.Contains(strings.ToLower(h.Path), q) {
				out = append(out, ch)
				break
			}
		}
	}
	return out
}
