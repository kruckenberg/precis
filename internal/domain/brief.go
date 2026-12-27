package domain

import "time"

// FileStatus describes how a path changed between base and head.
type FileStatus string

const (
	StatusAdded    FileStatus = "added"
	StatusModified FileStatus = "modified"
	StatusDeleted  FileStatus = "deleted"
	StatusRenamed  FileStatus = "renamed"
	StatusCopied   FileStatus = "copied"
)

// LineKind classifies a unified-diff line.
type LineKind string

const (
	LineContext LineKind = "context"
	LineAdd     LineKind = "add"
	LineDel     LineKind = "del"
	LineMeta    LineKind = "meta"
)

// DiffLine is one line inside a hunk.
type DiffLine struct {
	Kind LineKind `json:"kind"`
	Text string   `json:"text"`
}

// Hunk is a contiguous changed region of a file.
type Hunk struct {
	ID       string     `json:"id"`
	Path     string     `json:"path"`
	OldPath  string     `json:"oldPath,omitempty"`
	Status   FileStatus `json:"status"`
	Header   string     `json:"header"`
	OldStart int        `json:"oldStart"`
	OldLines int        `json:"oldLines"`
	NewStart int        `json:"newStart"`
	NewLines int        `json:"newLines"`
	Lines    []DiffLine `json:"lines"`
}

// FileDiff is the parsed change for a single path.
type FileDiff struct {
	Path      string     `json:"path"`
	OldPath   string     `json:"oldPath,omitempty"`
	Status    FileStatus `json:"status"`
	Binary    bool       `json:"binary"`
	Hunks     []Hunk     `json:"hunks"`
	Additions int        `json:"additions"`
	Deletions int        `json:"deletions"`
}

// Diff is a parsed unified diff for a ref range.
type Diff struct {
	Files []FileDiff `json:"files"`
}

// RiskNote is a deterministic or model-authored tradeoff/risk observation.
type RiskNote struct {
	Severity string `json:"severity"`
	Text     string `json:"text"`
}

// Chapter groups related hunks into a narrative step.
type Chapter struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Rationale string     `json:"rationale"`
	Risks     []RiskNote `json:"risks"`
	HunkIDs   []string   `json:"hunkIds"`
	Hunks     []Hunk     `json:"hunks"`
}

// Diagram is a visualization of the change, currently Mermaid source.
type Diagram struct {
	Format string `json:"format"`
	Source string `json:"source"`
}

// Metadata captures the refs and aggregate stats for a brief.
type Metadata struct {
	Repo        string    `json:"repo"`
	BaseRef     string    `json:"baseRef"`
	HeadRef     string    `json:"headRef"`
	BaseSHA     string    `json:"baseSha"`
	HeadSHA     string    `json:"headSha"`
	Range       string    `json:"range"`
	FileCount   int       `json:"fileCount"`
	Additions   int       `json:"additions"`
	Deletions   int       `json:"deletions"`
	GeneratedAt time.Time `json:"generatedAt"`
}

// ProviderInfo records which backends produced the brief.
type ProviderInfo struct {
	Forge   string `json:"forge"`
	Issues  string `json:"issues"`
	LLM     string `json:"llm"`
	Offline bool   `json:"offline"`
}

// IssueContext is optional intent pulled from an issue tracker.
type IssueContext struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url,omitempty"`
}

// ReviewBrief is the structured review artifact served to CLI and UI.
type ReviewBrief struct {
	ID       string        `json:"id"`
	Summary  string        `json:"summary"`
	Chapters []Chapter     `json:"chapters"`
	Diagram  Diagram       `json:"diagram"`
	Metadata Metadata      `json:"metadata"`
	Provider ProviderInfo  `json:"provider"`
	Intent   *IssueContext `json:"intent,omitempty"`
}

// FileSlice is a window of file contents at a specific ref.
type FileSlice struct {
	Path       string   `json:"path"`
	Ref        string   `json:"ref"`
	SHA        string   `json:"sha"`
	Start      int      `json:"start"`
	End        int      `json:"end"`
	TotalLines int      `json:"totalLines"`
	Lines      []string `json:"lines"`
	Missing    bool     `json:"missing"`
}

// Answer is a follow-up Q&A response.
type Answer struct {
	Text     string `json:"text"`
	Provider string `json:"provider"`
	Offline  bool   `json:"offline"`
}
