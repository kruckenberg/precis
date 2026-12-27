package localgit

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kruckenberg/precis/internal/forge"
)

// Repo is a read-only local git DiffSource/Forge.
type Repo struct {
	Root string
}

func New(root string) (*Repo, error) {
	if root == "" {
		root = "."
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	r := &Repo{Root: abs}
	out, err := r.git(context.Background(), "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %s", abs)
	}
	r.Root = strings.TrimSpace(out)
	return r, nil
}

func (r *Repo) Name() string { return "localgit" }

func (r *Repo) Resolve(ctx context.Context, rng forge.Range) (forge.ResolvedRange, error) {
	baseRef := rng.BaseRef
	if rng.ThreeDot {
		mergeBase, err := r.git(ctx, "merge-base", rng.BaseRef, rng.HeadRef)
		if err != nil {
			return forge.ResolvedRange{}, fmt.Errorf("merge-base %s %s: %w", rng.BaseRef, rng.HeadRef, err)
		}
		baseRef = strings.TrimSpace(mergeBase)
	}
	baseSHA, err := r.revParse(ctx, baseRef)
	if err != nil {
		return forge.ResolvedRange{}, fmt.Errorf("resolve base %s: %w", rng.BaseRef, err)
	}
	headSHA, err := r.revParse(ctx, rng.HeadRef)
	if err != nil {
		return forge.ResolvedRange{}, fmt.Errorf("resolve head %s: %w", rng.HeadRef, err)
	}
	return forge.ResolvedRange{
		Range:   rng,
		Repo:    r.Root,
		BaseSHA: baseSHA,
		HeadSHA: headSHA,
	}, nil
}

func (r *Repo) RawDiff(ctx context.Context, resolved forge.ResolvedRange) (string, error) {
	return r.git(ctx, "diff", "--no-color", "--no-ext-diff", "--find-renames", "--find-copies", resolved.BaseSHA, resolved.HeadSHA)
}

func (r *Repo) FileAt(ctx context.Context, sha, path string) (string, bool, error) {
	if sha == "" || path == "" {
		return "", true, nil
	}
	cmd := exec.CommandContext(ctx, "git", "-C", r.Root, "show", sha+":"+path)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := stderr.String()
		if strings.Contains(msg, "does not exist") || strings.Contains(msg, "exists on disk, but not in") || strings.Contains(msg, "bad file") {
			return "", true, nil
		}
		return "", false, fmt.Errorf("git show %s:%s: %s", sha, path, strings.TrimSpace(msg))
	}
	return stdout.String(), false, nil
}

func (r *Repo) revParse(ctx context.Context, ref string) (string, error) {
	out, err := r.git(ctx, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (r *Repo) git(ctx context.Context, args ...string) (string, error) {
	cmdArgs := append([]string{"-C", r.Root}, args...)
	cmd := exec.CommandContext(ctx, "git", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
