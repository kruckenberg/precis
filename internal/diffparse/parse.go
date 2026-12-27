package diffparse

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/kruckenberg/precis/internal/domain"
)

// Parse reads a unified diff produced by git and returns structured files/hunks.
func Parse(raw string) (domain.Diff, error) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

	var (
		diff    domain.Diff
		file    *domain.FileDiff
		hunk    *domain.Hunk
		hunkSeq int
		fileSeq int
		lineNo  int
	)

	flushHunk := func() {
		if file != nil && hunk != nil {
			file.Hunks = append(file.Hunks, *hunk)
			hunk = nil
		}
	}
	flushFile := func() {
		flushHunk()
		if file != nil {
			if file.Path == "" {
				file.Path = file.OldPath
			}
			diff.Files = append(diff.Files, *file)
			file = nil
		}
	}

	for scanner.Scan() {
		lineNo++
		line := scanner.Text()

		switch {
		case strings.HasPrefix(line, "diff --git "):
			flushFile()
			fileSeq++
			oldPath, newPath, err := parseDiffGit(line)
			if err != nil {
				return domain.Diff{}, fmt.Errorf("line %d: %w", lineNo, err)
			}
			file = &domain.FileDiff{
				Path:    newPath,
				OldPath: oldPath,
				Status:  domain.StatusModified,
			}
			if oldPath != newPath {
				file.Status = domain.StatusRenamed
			}

		case file == nil:
			// Skip preamble such as commit headers.
			continue

		case strings.HasPrefix(line, "new file mode "):
			file.Status = domain.StatusAdded
			file.OldPath = ""

		case strings.HasPrefix(line, "deleted file mode "):
			file.Status = domain.StatusDeleted
			file.Path = file.OldPath

		case strings.HasPrefix(line, "rename from "):
			file.Status = domain.StatusRenamed
			file.OldPath = strings.TrimPrefix(line, "rename from ")

		case strings.HasPrefix(line, "rename to "):
			file.Status = domain.StatusRenamed
			file.Path = strings.TrimPrefix(line, "rename to ")

		case strings.HasPrefix(line, "copy from "):
			file.Status = domain.StatusCopied
			file.OldPath = strings.TrimPrefix(line, "copy from ")

		case strings.HasPrefix(line, "copy to "):
			file.Status = domain.StatusCopied
			file.Path = strings.TrimPrefix(line, "copy to ")

		case strings.HasPrefix(line, "Binary files ") || line == "GIT binary patch":
			file.Binary = true

		case strings.HasPrefix(line, "@@ "):
			flushHunk()
			hunkSeq++
			parsed, err := parseHunkHeader(line)
			if err != nil {
				return domain.Diff{}, fmt.Errorf("line %d: %w", lineNo, err)
			}
			parsed.ID = fmt.Sprintf("h%d", hunkSeq)
			parsed.Path = file.Path
			parsed.OldPath = file.OldPath
			parsed.Status = file.Status
			hunk = parsed

		case hunk != nil && strings.HasPrefix(line, "\\"):
			hunk.Lines = append(hunk.Lines, domain.DiffLine{Kind: domain.LineMeta, Text: line})

		case hunk != nil && strings.HasPrefix(line, "+"):
			hunk.Lines = append(hunk.Lines, domain.DiffLine{Kind: domain.LineAdd, Text: strings.TrimPrefix(line, "+")})
			file.Additions++

		case hunk != nil && strings.HasPrefix(line, "-"):
			hunk.Lines = append(hunk.Lines, domain.DiffLine{Kind: domain.LineDel, Text: strings.TrimPrefix(line, "-")})
			file.Deletions++

		case hunk != nil && strings.HasPrefix(line, " "):
			hunk.Lines = append(hunk.Lines, domain.DiffLine{Kind: domain.LineContext, Text: strings.TrimPrefix(line, " ")})

		case hunk != nil && line == "":
			// Empty context lines are encoded as a single leading space; a truly
			// empty line ends the hunk in some producers, so ignore it.
			continue
		}
	}
	if err := scanner.Err(); err != nil {
		return domain.Diff{}, err
	}
	flushFile()
	_ = fileSeq
	return diff, nil
}

func parseDiffGit(line string) (oldPath, newPath string, err error) {
	rest := strings.TrimPrefix(line, "diff --git ")
	// Paths may contain spaces; git always prefixes with a/ and b/.
	aIdx := strings.Index(rest, "a/")
	bIdx := strings.LastIndex(rest, " b/")
	if aIdx != 0 || bIdx < 0 {
		return "", "", fmt.Errorf("unrecognized diff --git header %q", line)
	}
	oldPath = rest[2:bIdx]
	newPath = rest[bIdx+3:]
	if oldPath == "" || newPath == "" {
		return "", "", fmt.Errorf("empty path in diff --git header %q", line)
	}
	return oldPath, newPath, nil
}

func parseHunkHeader(line string) (*domain.Hunk, error) {
	// @@ -oldStart,oldLines +newStart,newLines @@ optional heading
	if !strings.HasPrefix(line, "@@ ") {
		return nil, fmt.Errorf("invalid hunk header %q", line)
	}
	end := strings.Index(line[3:], " @@")
	if end < 0 {
		return nil, fmt.Errorf("invalid hunk header %q", line)
	}
	ranges := line[3 : 3+end]
	parts := strings.Split(ranges, " ")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid hunk ranges %q", line)
	}
	oldStart, oldLines, err := parseRange(parts[0], '-')
	if err != nil {
		return nil, err
	}
	newStart, newLines, err := parseRange(parts[1], '+')
	if err != nil {
		return nil, err
	}
	return &domain.Hunk{
		Header:   line,
		OldStart: oldStart,
		OldLines: oldLines,
		NewStart: newStart,
		NewLines: newLines,
	}, nil
}

func parseRange(token string, prefix byte) (start, lines int, err error) {
	if token == "" || token[0] != prefix {
		return 0, 0, fmt.Errorf("invalid range token %q", token)
	}
	body := token[1:]
	startStr, linesStr, found := strings.Cut(body, ",")
	start, err = strconv.Atoi(startStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid range start %q", token)
	}
	if !found {
		return start, 1, nil
	}
	lines, err = strconv.Atoi(linesStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid range length %q", token)
	}
	return start, lines, nil
}
