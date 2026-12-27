package localgit

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kruckenberg/precis/internal/forge"
)

func TestLocalGitDiffAndFileAt(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, "init")
	run(t, dir, "config", "user.email", "precis@example.com")
	run(t, dir, "config", "user.name", "precis")
	write(t, dir, "hello.txt", "one\ntwo\nthree\n")
	run(t, dir, "add", "hello.txt")
	run(t, dir, "commit", "-m", "base")
	write(t, dir, "hello.txt", "one\nTWO\nthree\nfour\n")
	run(t, dir, "add", "hello.txt")
	run(t, dir, "commit", "-m", "head")

	repo, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	rng, err := forge.ParseRange("HEAD~1..HEAD")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := repo.Resolve(context.Background(), rng)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := repo.RawDiff(context.Background(), resolved)
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" {
		t.Fatal("expected a diff")
	}
	base, missing, err := repo.FileAt(context.Background(), resolved.BaseSHA, "hello.txt")
	if err != nil || missing {
		t.Fatalf("base file: missing=%v err=%v", missing, err)
	}
	if base != "one\ntwo\nthree\n" {
		t.Fatalf("base content %q", base)
	}
	head, missing, err := repo.FileAt(context.Background(), resolved.HeadSHA, "hello.txt")
	if err != nil || missing {
		t.Fatalf("head file: missing=%v err=%v", missing, err)
	}
	if head != "one\nTWO\nthree\nfour\n" {
		t.Fatalf("head content %q", head)
	}
	_, missing, err = repo.FileAt(context.Background(), resolved.HeadSHA, "nope.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !missing {
		t.Fatal("expected missing file")
	}
}

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
