package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kruckenberg/precis/internal/domain"
)

func TestReviewJSON(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "precis@example.com")
	git(t, dir, "config", "user.name", "precis")
	write(t, dir, "note.txt", "a\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "base")
	write(t, dir, "note.txt", "b\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "head")

	var stdout, stderr bytes.Buffer
	code := Run([]string{"precis", "review", "HEAD~1..HEAD", "--json", "--repo", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	var brief domain.ReviewBrief
	if err := json.Unmarshal(stdout.Bytes(), &brief); err != nil {
		t.Fatal(err)
	}
	if brief.Metadata.FileCount != 1 || brief.Summary == "" {
		t.Fatalf("%+v", brief)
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
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
