package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMarkdownTableCodeSpansBalanced pins the one table shape a formatter cannot
// survive: a pipe inside a code span. The formatter reflows the row at that pipe,
// keeps as many cells as the header has and drops the rest, so a cell is left
// with an odd number of backticks and the text behind the pipe is lost (26 such
// rows were rebuilt on 2026-12-22). Write the command in words instead.
func TestMarkdownTableCodeSpansBalanced(t *testing.T) {
	t.Parallel()

	const repoRoot = ".."

	gitOut, err := exec.CommandContext(t.Context(), "git", "-C", repoRoot, "ls-files", "-z", "--", "*.md").Output()
	if err != nil {
		t.Fatalf("git ls-files *.md: %v — the table-row guard requires git (fail loud, never skip)", err)
	}

	var offenders []string

	for path := range strings.SplitSeq(string(gitOut), "\x00") {
		if path == "" {
			continue
		}

		offenders = append(offenders, unbalancedTableCells(repoRoot, path)...)
	}

	if len(offenders) == 0 {
		return
	}

	t.Fatalf(
		"%d table row(s) with an odd number of backticks in a cell: a pipe inside a code "+
			"span split the row and a formatter dropped the cells past the header count; "+
			"reword the command without the pipe\n%s",
		len(offenders),
		strings.Join(offenders, "\n"),
	)
}

// unbalancedTableCells returns "path:line: <start of the row>" for every table row
// of one markdown file in which a cell holds an odd number of backticks. Lines
// inside a fenced code block are not tables.
func unbalancedTableCells(root, path string) []string {
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		return []string{path + ": unreadable: " + err.Error()}
	}

	var (
		found  []string
		fenced bool
	)

	for index, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced

			continue
		}

		if fenced || !strings.HasPrefix(trimmed, "|") {
			continue
		}

		if tableRowHasOddBacktickCell(line) {
			found = append(found, fmt.Sprintf("%s:%d: %.120s", path, index+1, trimmed))
		}
	}

	return found
}

// tableRowHasOddBacktickCell reports whether any cell of the row holds an odd
// number of backticks. Cells end at a pipe that is not escaped; a backtick that
// is escaped is a literal and does not open or close a code span.
func tableRowHasOddBacktickCell(line string) bool {
	count := 0

	for index, char := range line {
		escaped := index > 0 && line[index-1] == '\\'

		switch {
		case char == '|' && !escaped:
			if count%2 == 1 {
				return true
			}

			count = 0
		case char == '`' && !escaped:
			count++
		}
	}

	return count%2 == 1
}
