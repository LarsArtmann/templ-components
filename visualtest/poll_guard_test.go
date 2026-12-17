package visualtest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoRawChromedpPoll bans raw chromedp.Poll calls in this module (TODO
// #240): a bool-valued expression polled into a *string always fails JSON
// unmarshal and the caller retries forever — the mistake is only writable
// through the raw API. Every poll must go through pollBool / pollTrue /
// pollText, which force the correct expression/capture pairing (poll.go is
// the one allowed implementation site).
func TestNoRawChromedpPoll(t *testing.T) {
	t.Parallel()

	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if name := d.Name(); name == "testdata" || name == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") || path == "poll.go" {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if strings.Contains(string(src), "chromedp.Poll"+"(") {
			t.Errorf(
				"%s uses raw chromedp.Poll — use pollBool/pollTrue (booleans) or pollText (strings); see poll.go and the TODO #193 lesson",
				path,
			)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk visualtest module: %v", err)
	}
}

// TestLiteralSleepRatchet bans NEW literal-duration chromedp.Sleep calls
// (TODO #528). A named constant says what a wait is FOR and gives one place to
// tune it; a bare "700ms" makes every reader re-derive the reason. The sites
// that already exist are a baseline that may only shrink: replace a literal
// with a named constant when you touch its file, and lower the baseline with
// it.
func TestLiteralSleepRatchet(t *testing.T) {
	t.Parallel()

	const baseline = 19

	literal := regexp.MustCompile(`chromedp\.Sleep\(\s*(?:[0-9][0-9_]*\s*\*\s*)?time\.(?:Millisecond|Second|Minute)`)

	count := 0

	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if name := d.Name(); name == "testdata" || name == ".git" {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		for _, loc := range literal.FindAllIndex(src, -1) {
			count++

			if count > baseline {
				t.Errorf(
					"%s:%d: literal-duration chromedp.Sleep; name the wait (a constant that says what it is for) and lower the baseline here",
					path,
					1+strings.Count(string(src[:loc[0]]), "\n"),
				)
			}
		}

		return nil
	})
	if err != nil {
		t.Fatalf("walk visualtest module: %v", err)
	}

	if count < baseline {
		t.Logf(
			"literal-duration sleeps fell to %d; lower the baseline in TestLiteralSleepRatchet from %d",
			count,
			baseline,
		)
	}
}
