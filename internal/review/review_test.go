package review

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/kruckenberg/precis/internal/forge/localgit"
	"github.com/kruckenberg/precis/internal/issue"
	"github.com/kruckenberg/precis/internal/llm/offline"
)

func TestBuildFromLocalRepo(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "precis@example.com")
	git(t, dir, "config", "user.name", "precis")
	write(t, dir, "internal/domain/brief.go", "package domain\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "base")
	write(t, dir, "internal/domain/brief.go", "package domain\n\ntype Brief struct{}\n")
	write(t, dir, "README.md", "# demo\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "head")

	repo, err := localgit.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := &Service{
		Forge:  repo,
		Issues: issue.Noop{},
		LLM:    offline.New(),
		Now:    func() time.Time { return time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC) },
	}
	brief, resolved, err := svc.Build(context.Background(), "HEAD~1..HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if brief.Metadata.FileCount != 2 {
		t.Fatalf("files=%d", brief.Metadata.FileCount)
	}
	if len(brief.Chapters) < 2 {
		t.Fatalf("chapters=%d", len(brief.Chapters))
	}
	if !brief.Provider.Offline {
		t.Fatal("expected offline provider")
	}
	slice, err := svc.Context(context.Background(), resolved, "README.md", "head", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if slice.Missing || len(slice.Lines) != 1 || slice.Lines[0] != "# demo" {
		t.Fatalf("%+v", slice)
	}
}

func git(t *testing.T, dir string, args ...string) {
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
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
