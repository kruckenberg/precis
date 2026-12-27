package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kruckenberg/precis/internal/domain"
	"github.com/kruckenberg/precis/internal/forge/localgit"
	"github.com/kruckenberg/precis/internal/issue"
	"github.com/kruckenberg/precis/internal/llm/offline"
	"github.com/kruckenberg/precis/internal/review"
)

func TestBriefContextAndAsk(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "precis@example.com")
	git(t, dir, "config", "user.name", "precis")
	write(t, dir, "app.go", "package app\n\nfunc A() {}\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "base")
	write(t, dir, "app.go", "package app\n\nfunc A() {}\nfunc B() {}\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "head")

	repo, err := localgit.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	svc := &review.Service{Forge: repo, Issues: issue.Noop{}, LLM: offline.New()}
	brief, resolved, err := svc.Build(context.Background(), "HEAD~1..HEAD")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(svc, brief, resolved).Handler())
	t.Cleanup(srv.Close)

	res := get(t, srv.URL+"/api/brief")
	defer res.Body.Close()
	var got domain.ReviewBrief
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.ID == "" || len(got.Chapters) == 0 {
		t.Fatalf("brief: %+v", got)
	}

	res = get(t, srv.URL+"/api/context?path=app.go&side=head&start=1&end=3")
	defer res.Body.Close()
	var slice domain.FileSlice
	if err := json.NewDecoder(res.Body).Decode(&slice); err != nil {
		t.Fatal(err)
	}
	if slice.Missing || len(slice.Lines) == 0 {
		t.Fatalf("context: %+v", slice)
	}

	body, _ := json.Marshal(map[string]string{"question": "what are the risks?"})
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL+"/api/ask", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var ans domain.Answer
	if err := json.NewDecoder(res.Body).Decode(&ans); err != nil {
		t.Fatal(err)
	}
	if !ans.Offline || ans.Text == "" {
		t.Fatalf("answer: %+v", ans)
	}

	res = get(t, srv.URL+"/")
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("ui status %d", res.StatusCode)
	}
}

func get(t *testing.T, url string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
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
