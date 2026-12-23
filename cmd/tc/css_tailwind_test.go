package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCSSSyncCompilesWithTailwind is the compile proof behind `tc css sync`:
// string tests cannot show that Tailwind turns the synced files into CSS. A
// consumer that syncs and wires its entry gets the library's utility classes
// (from Go lookup maps and from .templ sources), its component CSS and the
// safelist in the compiled stylesheet; the same consumer without the library
// files gets none of them. Skips when tailwindcss is not on PATH.
func TestCSSSyncCompilesWithTailwind(t *testing.T) {
	t.Parallel()

	tailwind, err := exec.LookPath("tailwindcss")
	if err != nil {
		t.Skipf("tailwindcss not on PATH: %v", err)
	}

	root := newCSSConsumer(t, libraryVersion())
	entry := filepath.Join(root, "css", "app.css")
	writeCSSFile(t, filepath.Join(root, "internal", "views", "page.templ"), `<div class="text-center">own</div>`)

	compile := func() string {
		output := filepath.Join(t.TempDir(), "styles.css")

		buildErr := exec.CommandContext(t.Context(), tailwind, "--input", entry, "--output", output).Run()
		if buildErr != nil {
			t.Fatalf("tailwindcss: %v", buildErr)
		}

		return readCSSFile(t, output)
	}

	proofs := []struct {
		name     string
		selector string
	}{
		{name: "utility from a Go lookup map", selector: ".border-amber-200"},
		{name: "utility from a .templ source", selector: `.focus\:ring-inset`},
		{name: "component CSS", selector: ".tc-modal"},
		{name: "safelisted Grid class", selector: "minmax(160px,1fr)"},
	}

	before := compile()
	if !strings.Contains(before, ".text-center") {
		t.Fatalf("the consumer's own class is missing before the sync, so the compile proof is blind:\n%s", before)
	}

	for _, proof := range proofs {
		if strings.Contains(before, proof.selector) {
			t.Errorf("%s (%s) is present before the sync; the proof cannot show the sync added it", proof.selector,
				proof.name)
		}
	}

	if err := cssSync(root, defaultCSSOptions(), &strings.Builder{}); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry), "@source ", wiringBlock+"@source ", 1))

	if failures := cssCheck(root, defaultCSSOptions(), &strings.Builder{}); failures != 0 {
		t.Fatalf("cssCheck reported %d failure(s) on the synced, wired consumer", failures)
	}

	after := compile()

	for _, proof := range proofs {
		if !strings.Contains(after, proof.selector) {
			t.Errorf("%s (%s) is missing from the compiled stylesheet after the sync", proof.selector, proof.name)
		}
	}
}

func TestDistributionStylesheetCentersModal(t *testing.T) {
	t.Parallel()

	repoRoot := filepath.Join("..", "..")
	stylesheet := readCSSFile(t, filepath.Join(repoRoot, "templates", "styles.css"))

	const (
		selector    = "dialog.tc-modal{"
		declaration = "margin-inline:auto"
	)

	_, block, found := strings.Cut(stylesheet, selector)
	if !found {
		t.Fatalf("the compiled stylesheet lacks a %s rule", selector)
	}

	block, _, _ = strings.Cut(block, "}")

	if !strings.Contains(block, declaration) {
		t.Errorf("the dialog.tc-modal rule lacks %s; got declaration block:\n%s", declaration, block)
	}
}

// TestDistributionStylesheetLaysOutStylableSelect reads the compiled
// distribution stylesheet, where the source-level guards of the utils module
// cannot look: Tailwind expands `@variant dark` while it compiles, and the
// expansion decides whether a dark rule matches at all. Before 2026-12-22
// the picker's dark variants compiled to `::picker(select):where(.dark *)`,
// which matches nothing, so the dark picker opened white; the closed select
// compiled without a display of its own, so the shared `block` class wrapped
// the arrow under the text.
func TestDistributionStylesheetLaysOutStylableSelect(t *testing.T) {
	t.Parallel()

	repoRoot := filepath.Join("..", "..")
	stylesheet := readCSSFile(t, filepath.Join(repoRoot, "templates", "styles.css"))

	const closedSelector = "select.tc-select{"

	blocks := compiledRuleBlocks(stylesheet, closedSelector)
	if len(blocks) == 0 {
		t.Fatalf("the compiled stylesheet lacks a %s rule", closedSelector)
	}

	closed := strings.Join(blocks, ";")

	for _, declaration := range []string{"display:flex", "align-items:center"} {
		if !strings.Contains(closed, declaration) {
			t.Errorf("the %s rule lacks %s; got declaration blocks:\n%s", closedSelector, declaration, closed)
		}
	}

	const (
		darkPicker = "select.tc-select:where(.dark,.dark *)::picker(select){background-color:var(--color-gray-800)"
		darkHover  = "select.tc-select:where(.dark,.dark *) option:hover"
		lightHover = "select.tc-select option:hover"
		staleHint  = "recompile the targets listed in scripts/compiled-css-targets.txt"
	)

	if !strings.Contains(stylesheet, darkPicker) {
		t.Errorf("the compiled stylesheet lacks %q, so the dark picker opens white "+
			"(or the artifact is stale: %s)", darkPicker, staleHint)
	}

	for _, dead := range []string{"::picker(select):where(", "::picker-icon:where("} {
		if strings.Contains(stylesheet, dead) {
			t.Errorf("the compiled stylesheet carries %q: a dark variant attached to a picker "+
				"pseudo-element matches nothing", dead)
		}
	}

	lightIndex, darkIndex := strings.Index(stylesheet, lightHover), strings.Index(stylesheet, darkHover)
	if lightIndex == -1 || darkIndex == -1 {
		t.Fatalf("the compiled stylesheet lacks an option hover rule (light at %d, dark at %d; %s)",
			lightIndex, darkIndex, staleHint)
	}

	if darkIndex < lightIndex {
		t.Errorf("the dark option hover (offset %d) precedes the light one (offset %d): at equal "+
			"specificity the light hover wins and a hovered option loses its dark background", darkIndex, lightIndex)
	}
}

// compiledRuleBlocks returns the declaration blocks of every minified rule
// that begins with the selector, in stylesheet order: a minifier may split a
// selector list into one rule per selector, so one selector can own several.
func compiledRuleBlocks(stylesheet, selector string) []string {
	blocks := make([]string, 0, 2)

	for rest := stylesheet; ; {
		_, after, found := strings.Cut(rest, selector)
		if !found {
			return blocks
		}

		block, _, _ := strings.Cut(after, "}")
		blocks = append(blocks, block)
		rest = after
	}
}
