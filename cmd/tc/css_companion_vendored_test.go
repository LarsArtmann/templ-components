package main

import (
	"bytes"
	"path/filepath"
	"testing"
)

// companionCaseVendoredConsumer is a project whose library is vendored the way
// vendoredConsumer builds it and whose go.mod requires the companion at the
// version that ships the inventory. recorded is what vendor/modules.txt writes
// for the companion, "" for a tree that does not list it; tree is whether
// `go mod vendor` put its directory into the vendor tree.
func companionCaseVendoredConsumer(t *testing.T, recorded string, tree bool) string {
	t.Helper()

	companion := companionCaseUnderTest(t)
	root := vendoredConsumer(t, libraryVersion())
	companionCaseRequire(t, root, companion.shipsFrom)

	if tree {
		writeCSSFile(t, filepath.Join(root, "vendor", companion.modulePath, "shell.templ"),
			"package appshell\n\ntempl Shell() {\n\t<div class=\"appshell-drawer\"></div>\n}\n")
	}

	modulesTxt := "# " + libraryModulePath + " " + libraryVersion() + "\n\n## explicit; go 1.27\n" +
		libraryModulePath + "/layout\n"

	if recorded != "" {
		modulesTxt += "\n# " + companion.modulePath + " " + recorded + "\n\n## explicit; go 1.27\n" +
			companion.modulePath + "\n"
	}

	writeCSSFile(t, filepath.Join(root, "vendor", "modules.txt"), modulesTxt)

	return root
}

// companionCaseVendoredEntry is the entry of the vendored tests: the library
// stylesheet import vendoredConsumer writes, plus the `@source` lines the case
// asks for, the library's vendor directory and the companion's, which a
// consumer may name through a glob.
func companionCaseVendoredEntry(companion companionModule, library, scanned, glob bool) string {
	entry := "@import \"tailwindcss\" source(none);\n"

	if library {
		entry += "@source \"../vendor/" + libraryModulePath + "\";\n"
	}

	if scanned {
		scan := "../vendor/" + companion.modulePath

		if glob {
			scan += "/**/*.templ"
		}

		entry += companionCaseScanLine(scan)
	}

	return entry + "@import \"../vendor/" + libraryModulePath + "/" + vendoredStylesheetPath + "\";\n"
}

// TestCSSCompanionCheckVendoredLayout covers `tc css check` on a consumer that
// requires the companion and reads it from a vendor tree: the companion's
// directory must be in the tree, vendor/modules.txt must record the module at
// exactly the version go.mod pins, and an entry must scan the directory.
func TestCSSCompanionCheckVendoredLayout(t *testing.T) {
	t.Parallel()

	companion := companionCaseUnderTest(t)
	companionLine := `@source "../vendor/` + companion.modulePath + `";`
	libraryLine := `@source "../vendor/` + libraryModulePath + `";`
	notRefreshed := "run `go mod vendor`: the vendor tree was not refreshed after the bump"

	tests := []struct {
		name string
		// recorded is what vendor/modules.txt writes for the companion; "" leaves the module unlisted.
		recorded string
		// tree is whether `go mod vendor` put the companion's directory into the vendor tree.
		tree bool
		// library and companion say which of the two vendor directories the entry scans; glob is whether it
		// names the companion's through a glob.
		library   bool
		companion bool
		glob      bool
		failures  int
		want      []string
		absent    []string
	}{
		{
			name:      "present and matching",
			recorded:  companion.shipsFrom,
			tree:      true,
			library:   true,
			companion: true,
			want:      []string{"a Tailwind entry scans " + companion.modulePath + " (vendored)"},
		},
		{
			name:      "scanned through a glob",
			recorded:  companion.shipsFrom,
			tree:      true,
			library:   true,
			companion: true,
			glob:      true,
			want:      []string{"a Tailwind entry scans " + companion.modulePath + " (vendored)"},
		},
		{
			name:     "no entry scans the companion",
			recorded: companion.shipsFrom,
			tree:     true,
			library:  true,
			failures: 1,
			want: []string{
				"a Tailwind entry scans " + companion.modulePath + " (vendored)",
				companionLine,
			},
			absent: []string{"vendor tree carries " + companion.modulePath},
		},
		{
			name:      "directory missing",
			library:   true,
			companion: true,
			failures:  1,
			want: []string{
				"vendor tree carries " + companion.modulePath + " ({})",
				"the directory does not exist here",
				"run `go mod vendor` before Tailwind",
			},
			absent: []string{
				"not listed",
				"vendor tree matches the go.mod pin for " + companion.modulePath,
				companionLine,
			},
		},
		{
			name:      "modules.txt is stale",
			recorded:  companionCaseOlder,
			tree:      true,
			library:   true,
			companion: true,
			failures:  1,
			want: []string{
				"vendor tree matches the go.mod pin for " + companion.modulePath + " (" + companionCaseOlder + " vs " +
					companion.shipsFrom + ")",
				notRefreshed,
			},
			absent: []string{"vendor tree carries " + companion.modulePath},
		},
		{
			name:      "modules.txt does not list the companion",
			tree:      true,
			library:   true,
			companion: true,
			failures:  1,
			want: []string{
				"vendor tree matches the go.mod pin for " + companion.modulePath + " (not listed vs " +
					companion.shipsFrom + ")",
				notRefreshed,
			},
		},
		{
			// An entry that scans only the companion's vendor directory. The
			// library leg used to take any directory of a vendor tree that lists
			// the library for its own, so this entry passed it. It now reports
			// the class corpus missing beside the vendored stylesheet and the
			// missing library scan, which is the two failures, while the
			// companion leg passes.
			name:      "only the companion is scanned",
			recorded:  companion.shipsFrom,
			tree:      true,
			companion: true,
			failures:  2,
			want: []string{
				"a Tailwind entry scans " + companion.modulePath + " (vendored)",
				"a Tailwind entry reaches the library's classes",
				libraryLine,
			},
			absent: []string{"a Tailwind entry scans the library sources", companionLine},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root := companionCaseVendoredConsumer(t, test.recorded, test.tree)
			entry := companionCaseVendoredEntry(companion, test.library, test.companion, test.glob)
			writeCSSFile(t, filepath.Join(root, "css", starterEntryName), entry)

			var out bytes.Buffer

			failures := cssCheck(root, defaultCSSOptions(), &out)
			if failures != test.failures {
				t.Errorf("failures = %d, want %d:\n%s", failures, test.failures, out.String())
			}

			directory := filepath.Join(root, "vendor", companion.modulePath)

			companionCaseExpect(t, out.String(), directory, test.want, test.absent)
		})
	}
}
