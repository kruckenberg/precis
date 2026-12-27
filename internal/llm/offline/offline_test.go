package offline

import (
	"context"
	"strings"
	"testing"

	"github.com/kruckenberg/precis/internal/domain"
	"github.com/kruckenberg/precis/internal/llm"
)

func TestNarrateIsDeterministicAndOrdered(t *testing.T) {
	req := llm.BriefRequest{
		Metadata: domain.Metadata{BaseRef: "HEAD~1", HeadRef: "HEAD", FileCount: 3, Additions: 4, Deletions: 1},
		Diff: domain.Diff{Files: []domain.FileDiff{
			{Path: "web/src/App.tsx", Status: domain.StatusModified, Additions: 1, Hunks: []domain.Hunk{{ID: "h3", Path: "web/src/App.tsx"}}},
			{Path: "internal/domain/brief.go", Status: domain.StatusAdded, Additions: 2, Hunks: []domain.Hunk{{ID: "h1", Path: "internal/domain/brief.go"}}},
			{Path: "README.md", Status: domain.StatusModified, Additions: 1, Deletions: 1, Hunks: []domain.Hunk{{ID: "h2", Path: "README.md"}}},
		}},
	}
	a := New()
	s1, ch1, d1, err := a.Narrate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	s2, ch2, d2, err := a.Narrate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if s1 != s2 || d1.Source != d2.Source || len(ch1) != len(ch2) {
		t.Fatal("offline narrate is not deterministic")
	}
	if len(ch1) != 3 {
		t.Fatalf("got %d chapters", len(ch1))
	}
	if ch1[0].Title != "Intent and documentation" {
		t.Fatalf("first chapter %q", ch1[0].Title)
	}
	if ch1[1].Title != "Domain model" {
		t.Fatalf("second chapter %q", ch1[1].Title)
	}
	if ch1[2].Title != "Review UI" {
		t.Fatalf("third chapter %q", ch1[2].Title)
	}
	if !strings.Contains(d1.Source, "flowchart TD") {
		t.Fatalf("diagram: %s", d1.Source)
	}
}

func TestAskRisks(t *testing.T) {
	a := New()
	ans, err := a.Ask(context.Background(), llm.AskRequest{
		Question: "what are the risks?",
		Brief: domain.ReviewBrief{
			Chapters: []domain.Chapter{{
				Title: "Domain model",
				Risks: []domain.RiskNote{{Severity: "medium", Text: "watch the API"}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !ans.Offline || !strings.Contains(ans.Text, "watch the API") {
		t.Fatalf("%+v", ans)
	}
}
