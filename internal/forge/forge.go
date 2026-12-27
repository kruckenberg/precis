package forge

import (
	"context"
	"fmt"
	"strings"

	"github.com/kruckenberg/precis/internal/domain"
)

// Range is a resolved comparison between two git refs.
type Range struct {
	Spec     string
	BaseRef  string
	HeadRef  string
	ThreeDot bool
}

// ResolvedRange includes SHAs after the forge looks up the refs.
type ResolvedRange struct {
	Range
	Repo    string
	BaseSHA string
	HeadSHA string
}

// DiffSource reads diffs and file contents without mutating the target repo.
type DiffSource interface {
	Resolve(ctx context.Context, rng Range) (ResolvedRange, error)
	RawDiff(ctx context.Context, resolved ResolvedRange) (string, error)
	FileAt(ctx context.Context, sha, path string) (content string, missing bool, err error)
}

// Forge is a DiffSource that may later grow PR metadata and review comments.
// GitHub and GitHub Enterprise implementations should satisfy this boundary.
type Forge interface {
	DiffSource
	Name() string
}

// ParseRange accepts "base..head", "base...head", or a single ref treated as ref..HEAD.
// An empty spec defaults to HEAD~1..HEAD.
func ParseRange(spec string) (Range, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		spec = "HEAD~1..HEAD"
	}
	if strings.Contains(spec, "...") {
		base, head, ok := strings.Cut(spec, "...")
		if !ok || base == "" || head == "" {
			return Range{}, fmt.Errorf("invalid three-dot range %q", spec)
		}
		return Range{Spec: spec, BaseRef: base, HeadRef: head, ThreeDot: true}, nil
	}
	if strings.Contains(spec, "..") {
		base, head, ok := strings.Cut(spec, "..")
		if !ok || base == "" || head == "" {
			return Range{}, fmt.Errorf("invalid range %q", spec)
		}
		return Range{Spec: spec, BaseRef: base, HeadRef: head}, nil
	}
	return Range{Spec: spec + "..HEAD", BaseRef: spec, HeadRef: "HEAD"}, nil
}

// SliceFile returns a 1-indexed inclusive window of file lines.
func SliceFile(path, ref, sha, content string, start, end int) domain.FileSlice {
	lines := splitLines(content)
	total := len(lines)
	if start <= 0 {
		start = 1
	}
	if end <= 0 || end > total {
		end = total
	}
	if start > total {
		return domain.FileSlice{
			Path: path, Ref: ref, SHA: sha, Start: start, End: end,
			TotalLines: total, Lines: []string{}, Missing: content == "" && total == 0,
		}
	}
	if end < start {
		end = start
	}
	window := lines[start-1 : end]
	out := make([]string, len(window))
	copy(out, window)
	return domain.FileSlice{
		Path: path, Ref: ref, SHA: sha, Start: start, End: end,
		TotalLines: total, Lines: out,
	}
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
