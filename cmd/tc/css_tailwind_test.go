package main

import (
	"os/exec"
	"path/filepath"
	"regexp"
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

// TestDistributionStylesheetHasNoDeadDarkVariants sweeps every selector of the
// compiled distribution stylesheet for the dark variant that matches nothing.
// `@variant dark` nested inside a pseudo-element rule (`::name { @variant dark
// {...} }`) compiles to `::name:where(.dark, .dark *)`, which a minifier
// shortens to an empty `:where()`: a pseudo-element is not an element inside
// `.dark`, so the selector never matches and the dark declarations are lost
// without a word (the slider track and the Kanban pending ring kept their
// light colours in dark mode until 2026-12-23). The legal form anchors the
// dark block on the element and nests `&::name` inside it, which puts the
// `:where(` after an element, a class or an attribute, as every compiled
// `dark:` utility does.
func TestDistributionStylesheetHasNoDeadDarkVariants(t *testing.T) {
	t.Parallel()

	repoRoot := filepath.Join("..", "..")
	stylesheet := readCSSFile(t, filepath.Join(repoRoot, "templates", "styles.css"))

	// A `:where(` directly after a pseudo-element: every `::name` form (the
	// name may carry an argument list, as in `::picker(select)`) and the
	// legacy single-colon `:after` / `:before` a minifier emits.
	deadWhere := regexp.MustCompile(`(?:::[\w-]+(?:\([^()]*\))?|:(?:after|before)):where\(`)

	const staleHint = "recompile the targets listed in scripts/compiled-css-targets.txt"

	for _, selector := range compiledSelectors(stylesheet) {
		// An empty `:is()` matches nothing as well: the compiler emitted it
		// in front of the dead `:where()` for the Kanban insertion line.
		empty := strings.Contains(selector, ":where()") || strings.Contains(selector, ":is()")
		afterPseudoElement := deadWhere.MatchString(selector)

		if !empty && !afterPseudoElement {
			continue
		}

		t.Errorf("the compiled stylesheet carries the selector %q: its :where() matches nothing (empty, or "+
			"attached to a pseudo-element), so the dark declarations inside never apply; anchor @variant dark on "+
			"the element and nest &::name inside it (a stale artifact looks the same: %s)", selector, staleHint)
	}
}

// compiledSelectors returns the prelude of every block of a stylesheet that is
// not an at-rule: the selector of every rule, nested ones included. Only a
// rule precedes a brace, so a prelude is never a declaration; comments, strings
// and parenthesised values are skipped so a brace inside one cannot split a
// selector.
func compiledSelectors(stylesheet string) []string {
	stylesheet = regexp.MustCompile(`/\*.*?\*/`).ReplaceAllString(stylesheet, "")

	selectors := make([]string, 0, 512)

	var (
		start  int
		quote  rune
		parens int
	)

	for index, char := range stylesheet {
		if quote != 0 {
			if char == quote {
				quote = 0
			}

			continue
		}

		switch char {
		case '\'', '"':
			quote = char
		case '(':
			parens++
		case ')':
			parens--
		case '{':
			if parens != 0 {
				continue
			}

			if prelude := strings.TrimSpace(stylesheet[start:index]); !strings.HasPrefix(prelude, "@") {
				selectors = append(selectors, prelude)
			}

			start = index + 1
		case '}', ';':
			if parens == 0 {
				start = index + 1
			}
		}
	}

	return selectors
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
