package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPackageDepsCoverPackageFiles keeps the --list-deps output honest
// (backlog #285, 2026-09-23): every non-test, non-generated .go file in a
// mirrored package must be either listed in packageDeps[pkg] (a sibling
// `tc add` does not copy) or be a *_types.go companion (which `tc add`
// copies automatically next to its .templ). The kanban, chart,
// calendar-nav, and heading-tag helper files all predate this test and were
// silently missing from `tc add <component> --list-deps`.
func TestPackageDepsCoverPackageFiles(t *testing.T) {
	t.Parallel()

	for _, pkg := range mirroredPackages {
		entries, err := os.ReadDir(filepath.Join("..", "..", pkg))
		if err != nil {
			t.Fatalf("read package dir %s: %v", pkg, err)
		}

		listed := make(map[string]bool)
		for _, dep := range packageDeps[pkg] {
			listed[dep] = true
		}

		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") {
				continue
			}

			switch {
			case strings.HasSuffix(name, "_test.go"),
				strings.HasSuffix(name, "_templ.go"),
				strings.HasSuffix(name, "_types.go"),
				name == "doc.go":
				continue
			}

			if !listed[name] {
				t.Errorf(
					"%s/%s is not listed in packageDeps[%q] — add it (the deps listing must match what a vendored component needs)",
					pkg,
					name,
					pkg,
				)
			}
		}

		// Listed entries must also exist on disk — a stale dep name is as
		// misleading as a missing one.
		for _, dep := range packageDeps[pkg] {
			if _, err := os.Stat(filepath.Join("..", "..", pkg, dep)); err != nil {
				t.Errorf("packageDeps[%q] lists %q which does not exist", pkg, dep)
			}
		}
	}
}

// TestPackageDepsCoverEmbedInputs keeps the --list-deps listing buildable by
// hand: every //go:embed input of a listed .go file must be listed too, or a
// consumer that copies the listed files fails with "pattern ...: no matching
// files found" (errorpage/embed.go embeds static/shell.css and
// layout/embed.go embeds static/htmx.min.js, styles/*.css, found
// 2026-12-15). Glob patterns are compared after expansion to file names.
func TestPackageDepsCoverEmbedInputs(t *testing.T) {
	t.Parallel()

	cases := []struct {
		pkg    string
		embeds string
	}{
		{pkg: pkgErrorpage, embeds: "embed.go"},
		{pkg: pkgLayout, embeds: "embed.go"},
	}

	for _, tcase := range cases {
		t.Run(tcase.pkg, func(t *testing.T) {
			t.Parallel()

			listed := make(map[string]bool)
			for _, dep := range packageDeps[tcase.pkg] {
				listed[dep] = true
			}

			if !listed[tcase.embeds] {
				t.Fatalf("packageDeps[%q] does not list %s", tcase.pkg, tcase.embeds)
			}

			for _, input := range embedInputs(t, tcase.pkg, tcase.embeds) {
				if !listed[input] {
					t.Errorf(
						"packageDeps[%q] lists %s but not its //go:embed input %q: a hand copy of the listed files fails to build",
						tcase.pkg,
						tcase.embeds,
						input,
					)
				}
			}
		})
	}
}

// embedInputs returns the package-relative paths named by the //go:embed
// directives in <pkg>/<file>, glob patterns expanded.
func embedInputs(t *testing.T, pkg, file string) []string {
	t.Helper()

	pkgDir := filepath.Join("..", "..", pkg)

	content, err := os.ReadFile(filepath.Join(pkgDir, file))
	if err != nil {
		t.Fatalf("read %s/%s: %v", pkg, file, err)
	}

	var inputs []string

	for line := range strings.SplitSeq(string(content), "\n") {
		pattern, ok := strings.CutPrefix(line, "//go:embed ")
		if !ok {
			continue
		}

		matches, err := filepath.Glob(filepath.Join(pkgDir, strings.TrimSpace(pattern)))
		if err != nil {
			t.Fatalf("expand %s/%s embed pattern %q: %v", pkg, file, pattern, err)
		}

		if len(matches) == 0 {
			t.Fatalf("%s/%s embeds %q but nothing matches it", pkg, file, pattern)
		}

		for _, match := range matches {
			rel, err := filepath.Rel(pkgDir, match)
			if err != nil {
				t.Fatalf("rel path of %s: %v", match, err)
			}

			inputs = append(inputs, filepath.ToSlash(rel))
		}
	}

	if len(inputs) == 0 {
		t.Fatalf("%s/%s has no //go:embed input: drop it from the test table", pkg, file)
	}

	return inputs
}
