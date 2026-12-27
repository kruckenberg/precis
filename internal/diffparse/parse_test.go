package diffparse

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kruckenberg/precis/internal/domain"
)

func TestParseBasicGolden(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "basic.diff"))
	if err != nil {
		t.Fatal(err)
	}
	diff, err := Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Files) != 5 {
		t.Fatalf("got %d files, want 5", len(diff.Files))
	}

	readme := diff.Files[0]
	if readme.Path != "README.md" || readme.Status != domain.StatusModified {
		t.Fatalf("readme: %+v", readme)
	}
	if readme.Additions != 2 || readme.Deletions != 1 {
		t.Fatalf("readme stats +%d -%d", readme.Additions, readme.Deletions)
	}
	if len(readme.Hunks) != 1 || readme.Hunks[0].NewStart != 1 {
		t.Fatalf("readme hunks: %+v", readme.Hunks)
	}

	added := diff.Files[1]
	if added.Status != domain.StatusAdded || added.Path != "internal/domain/brief.go" {
		t.Fatalf("added: %+v", added)
	}

	renamed := diff.Files[2]
	if renamed.Status != domain.StatusRenamed || renamed.OldPath != "old/name.go" || renamed.Path != "new/name.go" {
		t.Fatalf("renamed: %+v", renamed)
	}

	deleted := diff.Files[3]
	if deleted.Status != domain.StatusDeleted || deleted.Path != "gone.txt" {
		t.Fatalf("deleted: %+v", deleted)
	}

	binary := diff.Files[4]
	if !binary.Binary || binary.Path != "logo.png" {
		t.Fatalf("binary: %+v", binary)
	}
}

func TestParseHunkHeaderWithoutCounts(t *testing.T) {
	raw := `diff --git a/a.txt b/a.txt
--- a/a.txt
+++ b/a.txt
@@ -1 +1 @@
-a
+b
`
	diff, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	h := diff.Files[0].Hunks[0]
	if h.OldStart != 1 || h.OldLines != 1 || h.NewStart != 1 || h.NewLines != 1 {
		t.Fatalf("unexpected hunk range: %+v", h)
	}
}

func TestParseRejectsBadHeader(t *testing.T) {
	_, err := Parse("diff --git a/only-one-path\n")
	if err == nil {
		t.Fatal("expected error")
	}
}
