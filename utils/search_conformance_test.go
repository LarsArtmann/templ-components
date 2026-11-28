package utils

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// searchConformancePath is the shared corpus: the SAME file go-cqrs-lite
// `search/v4` replays against its Go engine (search_conformance_test there).
// Copying it here is deliberate — this library does not import go-cqrs-lite
// (ADR-0051) — so a change to the rule on either side shows up as a diff of
// this fixture, never as silent drift.
const searchConformancePath = "testdata/search_conformance.json"

type searchConformanceField struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

type searchConformanceDoc struct {
	ID     string            `json:"id"`
	Fields map[string]string `json:"fields"`
}

type searchConformanceCase struct {
	Name   string                   `json:"name"`
	Query  string                   `json:"query"`
	Fields []searchConformanceField `json:"fields"`
	Docs   []searchConformanceDoc   `json:"docs"`
	Want   []string                 `json:"want"`
}

type searchConformanceCorpus struct {
	Version int                     `json:"version"`
	Cases   []searchConformanceCase `json:"cases"`
}

// searchConformanceHarness runs tcSearch.rank over every case and prints one
// JSON object per line: {"name":…,"got":[ids]}. The driver half is switched
// off (it needs a DOM); the scoring half is what the corpus pins.
const searchConformanceHarness = `
globalThis.window = {tcSearchDriverAttached: true};
` + SearchMatcherJS + `
var input = JSON.parse(require('fs').readFileSync(process.argv[2], 'utf8'));
var out = [];
input.cases.forEach(function(c) {
	out.push({name: c.name, got: window.tcSearch.rank(c.query, c.fields, c.docs).map(function(h) { return h.id; })});
});
process.stdout.write(JSON.stringify(out));
`

// TestSearchConformanceCorpus replays the shared conformance corpus against
// the JavaScript matcher and asserts the identical order the Go rule
// produces. It runs the REAL script (SearchMatcherJS) in node — not a Go
// twin — so the test fails when the two runtimes disagree.
//
// Skips, loudly, when node is not on PATH (nix run .#verify and the
// crossbrowser lane ship node; a bare CI runner may not). The skip is a
// missing verdict, not a pass: read the output before claiming the corpus
// ran.
func TestSearchConformanceCorpus(t *testing.T) {
	t.Parallel()

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip(
			"node not on PATH — the search conformance replay did NOT run; run it where node exists (nix run .#verify)",
		)
	}

	raw, err := os.ReadFile(searchConformancePath)
	if err != nil {
		t.Fatalf("read %s: %v", searchConformancePath, err)
	}

	var corpus searchConformanceCorpus
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatalf("decode %s: %v", searchConformancePath, err)
	}

	if corpus.Version != 1 || len(corpus.Cases) == 0 {
		t.Fatalf(
			"%s: version %d with %d cases; want version 1 and at least one case",
			searchConformancePath,
			corpus.Version,
			len(corpus.Cases),
		)
	}

	dir := t.TempDir()

	script := filepath.Join(dir, "conformance.js")
	if err := os.WriteFile(script, []byte(searchConformanceHarness), 0o600); err != nil {
		t.Fatalf("write harness: %v", err)
	}

	data := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(data, raw, 0o600); err != nil {
		t.Fatalf("write cases: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, node, script, data).CombinedOutput()
	if err != nil {
		t.Fatalf("node conformance replay: %v\n%s", err, strings.TrimSpace(string(out)))
	}

	var got []struct {
		Name string   `json:"name"`
		Got  []string `json:"got"`
	}

	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode replay output: %v\n%s", err, strings.TrimSpace(string(out)))
	}

	if len(got) != len(corpus.Cases) {
		t.Fatalf("replay returned %d results for %d cases", len(got), len(corpus.Cases))
	}

	for i, result := range got {
		want := corpus.Cases[i]
		if result.Name != want.Name {
			t.Fatalf("case %d: replay name %q, want %q (order changed)", i, result.Name, want.Name)
		}

		if strings.Join(result.Got, ",") != strings.Join(want.Want, ",") {
			t.Errorf("case %q (query %q): JS order %v, want %v", want.Name, want.Query, result.Got, want.Want)

			continue
		}

		t.Logf("case %q (query %q): %v ✓", want.Name, want.Query, result.Got)
	}
}

// TestSearchMatcherCorpusIsWellFormed guards the corpus fixture itself: the
// replay is only meaningful while every case carries the fields the matcher
// reads (name, query, fields, docs with an id, want). A partial copy or an
// editor reformatting that drops a key is caught here rather than as a
// mysterious order mismatch.
func TestSearchMatcherCorpusIsWellFormed(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(searchConformancePath)
	if err != nil {
		t.Fatalf("read %s: %v", searchConformancePath, err)
	}

	var corpus searchConformanceCorpus
	if err := json.Unmarshal(raw, &corpus); err != nil {
		t.Fatalf("decode %s: %v", searchConformancePath, err)
	}

	sawEmptyQuery := false

	for _, c := range corpus.Cases {
		if c.Name == "" || len(c.Fields) == 0 || len(c.Docs) == 0 || len(c.Want) == 0 {
			t.Errorf("%s: case %q is incomplete (needs fields, docs and want)", searchConformancePath, c.Name)
		}

		if c.Query == "" {
			sawEmptyQuery = true
		}

		for _, doc := range c.Docs {
			if doc.ID == "" {
				t.Errorf("%s: case %q has a doc without an id", searchConformancePath, c.Name)
			}
		}
	}

	if !sawEmptyQuery {
		t.Errorf("%s lost the empty-query case (document order, nothing filtered)", searchConformancePath)
	}
}
