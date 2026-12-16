package utils

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestHTMLIgnoreClassCountMatchesDocs pins the ignore-class count that
// scripts/check-html-valid.sh prints ("M documented ignore classes") against
// the hand-written numbers in FEATURES.md and the ritual doc's ledger. The
// script derives M by splitting IGNORE_RE on '|'; the docs retype it, and the
// next vnu pin bump is exactly when the three drift apart.
func TestHTMLIgnoreClassCountMatchesDocs(t *testing.T) {
	t.Parallel()

	script, err := os.ReadFile("../scripts/check-html-valid.sh")
	if err != nil {
		t.Fatalf(
			"read ../scripts/check-html-valid.sh: %v\nIf the script was deliberately removed, delete this test too.",
			err,
		)
	}

	count := ignoreClassCount(t, string(script))

	features := readDoc(t, "FEATURES.md")
	assertCount(
		t,
		features,
		`(\d+) documented ignore classes`,
		"FEATURES.md documented ignore classes",
		count,
	)

	ritual := readDoc(t, "docs", "testing", "html-validation-ritual.md")

	// The ritual doc carries no typed "M" (its echoed-output quote shows the
	// placeholder letter); its ledger table carries one arm row per ignore
	// class (each row's verdict is a KEEP/PRUNE cell), so its row count is
	// the same M the script prints.
	ledgerRe := regexp.MustCompile(`(?m)^\| .* \| (KEEP|PRUNE)`)
	if got := len(ledgerRe.FindAllString(string(ritual), -1)); got != count {
		t.Errorf(
			"docs/testing/html-validation-ritual.md ledger table has %d arm rows; "+
				"actual is %d — scripts/check-html-valid.sh IGNORE_RE, FEATURES.md, "+
				"and the ritual doc must all agree",
			got,
			count,
		)
	}
}

// ignoreClassCount extracts the IGNORE_RE='...' assignment from the validation
// script and counts its alternatives exactly as the script's closing echo
// does (tr '|' '\n' | wc -l): split on every '|', trim, drop empties.
func ignoreClassCount(t *testing.T, script string) int {
	t.Helper()

	lineRe := regexp.MustCompile(`(?m)^IGNORE_RE=(.*)$`)

	m := lineRe.FindStringSubmatch(script)
	if m == nil {
		t.Fatal("scripts/check-html-valid.sh has no IGNORE_RE= line")

		return 0
	}

	value := strings.TrimSpace(m[1])
	if !strings.HasPrefix(value, "'") || !strings.HasSuffix(value, "'") || len(value) < 2 {
		t.Fatalf("IGNORE_RE is no longer a single-quoted one-line assignment: %q", value)

		return 0
	}

	value = value[1 : len(value)-1]
	if strings.ContainsAny(value, "'\n") {
		t.Fatalf("IGNORE_RE spans more than one line or re-quotes; the count parser cannot handle it: %q", value)

		return 0
	}

	count := 0

	for alt := range strings.SplitSeq(value, "|") {
		if strings.TrimSpace(alt) != "" {
			count++
		}
	}

	return count
}
