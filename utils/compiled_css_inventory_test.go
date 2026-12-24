package utils

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// compiledCSSTargetsFile is the single source of truth for compiled CSS
// distribution targets — shared with scripts/release.sh (recompile) and
// scripts/check-css-minified.sh (minification guard). Format: one
// "<input> <output>" pair per repo-relative line, # comments allowed.
const compiledCSSTargetsFile = "../scripts/compiled-css-targets.txt"

// readCompiledCSSTargets parses the shared target list and returns the
// compiled output paths. It fails the test loudly when the fixture is
// missing — a guard that owns its fixture never skips (AGENTS.md rule).
func readCompiledCSSTargets(t *testing.T) []string {
	t.Helper()

	data, err := os.ReadFile(compiledCSSTargetsFile)
	if err != nil {
		t.Fatalf(
			"read %s: %v — the inventory guard owns this fixture (fail loud, never skip)",
			compiledCSSTargetsFile,
			err,
		)
	}

	var outputs []string

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) != 2 {
			t.Fatalf("%s: malformed line %q — want exactly \"<input> <output>\"", compiledCSSTargetsFile, line)
		}

		outputs = append(outputs, filepath.ToSlash(parts[1]))
	}

	if len(outputs) == 0 {
		t.Fatalf("%s lists no targets — the compiled-CSS guards are dead without entries", compiledCSSTargetsFile)
	}

	return outputs
}

// TestCompiledCSSInventory pins the tracked compiled-CSS artifact set.
//
// Everything else with an .out.css suffix was dead weight: compiled output of
// a preset-scaffolder subcommand that never shipped (the shipped commands are
// `tc init` and `tc add`), byte-identical duplicates
// of static/app.css, and website output the Astro/Vite build regenerates.
// They were removed 2026-09-13 after audit (see AGENTS.md "CSS artifact
// inventory"). This guard keeps the tracked set at exactly the targets that
// scripts/compiled-css-targets.txt lists — the BuildFlow tailwind-build
// daemon repeatedly resurrects stray compiled CSS in the working tree
// (proven 2026-09-13: it re-added six deleted artifacts within hours), so
// the invariant is asserted against `git ls-files` (what consumers actually
// receive), not the worktree, where ignored litter reappears on every daemon
// cycle.
func TestCompiledCSSInventory(t *testing.T) {
	t.Parallel()

	repoRoot := ".."

	targets := readCompiledCSSTargets(t)

	var wantOut []string

	for _, target := range targets {
		if strings.HasSuffix(target, ".out.css") {
			wantOut = append(wantOut, target)
		}
	}

	gitOut, err := exec.CommandContext(t.Context(), "git", "-C", repoRoot, "ls-files", "--", "*.out.css").Output()
	if err != nil {
		t.Fatalf("git ls-files *.out.css: %v — the tracked-artifact guard requires git (fail loud, never skip)", err)
	}

	var gotOut []string

	for line := range strings.SplitSeq(strings.TrimSpace(string(gitOut)), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			gotOut = append(gotOut, filepath.ToSlash(line))
		}
	}

	sort.Strings(gotOut)
	sort.Strings(wantOut)

	if strings.Join(gotOut, ",") != strings.Join(wantOut, ",") {
		t.Fatalf(
			"tracked .out.css set drifted.\n want: %v\n got:  %v\n\nIf you added a compiled artifact intentionally, add it to scripts/compiled-css-targets.txt AND give it an in-repo consumer or a release.sh compile line — artifacts nobody consumes are daemon-recompile churn bait.",
			wantOut,
			gotOut,
		)
	}

	var litter []string

	litter, err = findUntrackedOutCSSLitter(repoRoot, wantOut)
	if err != nil {
		t.Logf("walk repo for untracked .out.css litter: %v", err)
	}

	for _, path := range litter {
		t.Logf(
			"untracked .out.css litter in worktree (gitignored, daemon-recompile residue — safe to delete): %s",
			path,
		)
	}

	for _, mustExist := range targets {
		if _, statErr := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(mustExist))); statErr != nil {
			t.Errorf(
				"distribution target missing: %s (%v) — restore it or update scripts/compiled-css-targets.txt (single source, shared with release.sh and check-css-minified.sh)",
				mustExist,
				statErr,
			)
		}
	}

	// The 2026-10-06 zombie sweep: cmd/tc/_sources/starter shipped dead
	// compiled artifacts — styles.css and templ-components-theme.out.css —
	// none read by tc init. styles.css evaded both guards for months because
	// it lacked the .out.css suffix while the daemon kept recompiling it.
	// templ-components-theme.css was on this list too, but that was a
	// misdiagnosis: it is a SOURCE the scaffold needs — templates/app.css
	// (the byte-equality canon) imports it, and tc init now scaffolds all
	// three. Refuse only the compiled artifacts; for styles.css the refusal
	// is git-tracked-based because the BuildFlow tailwind-build provider
	// legitimately rewrites it as untracked compile litter on every run
	// (gitignored, same class as examples/demo/demo.out.css).
	for _, zombie := range []string{
		"cmd/tc/_sources/starter/styles.css",
		"cmd/tc/_sources/starter/templ-components-theme.out.css",
	} {
		tracked, lsErr := gitLsFiles(repoRoot, zombie)
		if lsErr != nil {
			t.Fatalf("git ls-files %s: %v", zombie, lsErr)
		}

		if tracked {
			t.Errorf(
				"%s is git-tracked — it is compiled tailwindcss output (tc init never ships it); git rm it and keep it gitignored, do not re-add it",
				zombie,
			)
		}
	}
}

// TestCompiledCSSOutputsArePrettierIgnored keeps every compiled stylesheet
// output out of prettier's reach.
//
// Prettier's format step rewrites a minified artifact into thousands of
// lines; the CSS freshness job then answers "stale", and the pre-commit hook
// re-expands the file on every attempt to commit the recompiled one. It
// happened to examples/demo/static/app.css on 2026-09-13 (TODO #125) and to
// errorpage/static/shell.css on 2026-12-23 (master red on two jobs for nine
// hours). The ignore file is the mechanism and the targets list is the single
// source of truth, so a new target that forgets the ignore file fails here.
func TestCompiledCSSOutputsArePrettierIgnored(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../.prettierignore")
	if err != nil {
		t.Fatalf("read ../.prettierignore: %v", err)
	}

	ignored := map[string]bool{}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)

		if line != "" && !strings.HasPrefix(line, "#") {
			ignored[strings.TrimSuffix(line, "/")] = true
		}
	}

	for _, output := range readCompiledCSSTargets(t) {
		if !ignored[output] {
			t.Errorf(
				"%s is a compiled stylesheet: add it to .prettierignore, or prettier's format step expands it and the CSS freshness job answers stale",
				output,
			)
		}
	}
}

// gitLsFiles reports whether the given repo-relative path is git-tracked.
func gitLsFiles(repoRoot, path string) (bool, error) {
	cmd := exec.CommandContext(context.Background(), "git", "-C", repoRoot, "ls-files", "--", path)

	out, err := cmd.Output()
	if err != nil {
		return false, err
	}

	return len(strings.TrimSpace(string(out))) > 0, nil
}

// findUntrackedOutCSSLitter walks the worktree for .out.css files outside the
// tracked set — gitignored daemon-recompile residue, reported informationally.
func findUntrackedOutCSSLitter(repoRoot string, wantOut []string) ([]string, error) {
	var litter []string

	err := filepath.Walk(repoRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == "node_modules" || info.Name() == "dist" {
				return filepath.SkipDir
			}

			return nil
		}

		if strings.HasSuffix(path, ".out.css") {
			rel, relErr := filepath.Rel(repoRoot, path)
			if relErr != nil {
				return relErr
			}

			if !slices.Contains(wantOut, filepath.ToSlash(rel)) {
				litter = append(litter, rel)
			}
		}

		return nil
	})

	return litter, err
}
