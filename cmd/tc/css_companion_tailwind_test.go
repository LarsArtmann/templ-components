package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// proofTailwindCompanionModule is the companion module `tc css sync`
	// copies an inventory for.
	proofTailwindCompanionModule = "github.com/larsartmann/go-appkit/appshell"
	// proofTailwindCompanionVersion is the go.mod pin of the companion fixture:
	// the version the code names as the first one that ships the inventory.
	proofTailwindCompanionVersion = "v0.1.1"
	// proofTailwindInventoryName is the class inventory the fixture ships.
	proofTailwindInventoryName = "appshell-classes.txt"
	// proofTailwindInventory is that inventory: the classes of three appshell
	// sources, min-h-48 among them.
	proofTailwindInventory = "flex min-h-48 items-center justify-center p-6\n" +
		"mt-3 text-lg font-semibold text-gray-900 dark:text-gray-100\n" +
		"mx-auto h-8 w-8 text-gray-400 dark:text-gray-500\n"
	// proofTailwindSelector is the compiled form of a class that no library
	// file names, so only an entry line that scans the companion inventory can
	// put it into the stylesheet.
	proofTailwindSelector = ".min-h-48"
)

// proofTailwindFixtureModule writes the smallest module the go tool resolves
// offline: a go.mod naming modulePath and nothing else, so it needs no go.sum.
func proofTailwindFixtureModule(t *testing.T, modulePath string) string {
	t.Helper()

	directory := t.TempDir()
	writeCSSFile(t, filepath.Join(directory, "go.mod"), "module "+modulePath+"\n\ngo 1.27\n")

	return directory
}

// proofTailwindConsumer is the smallest project `tc css sync` copies a
// companion inventory for: a go.mod that requires the library and the
// companion, and the harness's Tailwind entry. Both requirements point at
// fixture directories written at run time, because the sync resolves the
// companion with `go list -m` in the consumer's module and the test must need
// neither a module cache nor a go.sum nor the network. The companion fixture
// stands in for appshell v0.1.1: the published v0.1.0 ships no inventory.
func proofTailwindConsumer(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	companion := proofTailwindFixtureModule(t, proofTailwindCompanionModule)
	writeCSSFile(t, filepath.Join(companion, proofTailwindInventoryName), proofTailwindInventory)
	writeCSSFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27\n\nrequire (\n\t"+
		libraryModulePath+" "+libraryVersion()+"\n\t"+proofTailwindCompanionModule+" "+
		proofTailwindCompanionVersion+"\n)\n\n"+
		"replace "+libraryModulePath+" => "+proofTailwindFixtureModule(t, libraryModulePath)+"\n\n"+
		"replace "+proofTailwindCompanionModule+" => "+companion+"\n")
	writeCSSFile(t, filepath.Join(root, "css", "app.css"), consumerEntry)
	writeCSSFile(t, filepath.Join(root, "internal", "views", "page.templ"), `<div class="text-center">own</div>`)

	return root
}

// proofTailwindSourceLine returns the `@source` line `tc css sync` printed for
// the companion inventory, taken from the sync output itself.
func proofTailwindSourceLine(t *testing.T, out string) string {
	t.Helper()

	line := ""

	for raw := range strings.SplitSeq(out, "\n") {
		start := strings.Index(raw, `@source "`)
		if start < 0 || !strings.Contains(raw, proofTailwindInventoryName) {
			continue
		}

		if line != "" {
			t.Fatalf("the sync output names the %s line twice; got:\n%s", proofTailwindInventoryName, out)
		}

		line = strings.TrimSpace(raw[start:])
	}

	if !strings.HasSuffix(line, `";`) {
		t.Fatalf("the sync output names no @source line for %s; got:\n%s", proofTailwindInventoryName, out)
	}

	return line
}

// TestCSSCompanionInventoryCompilesWithTailwind is the compile proof behind the
// companion half of `tc css sync`: string tests cannot show that Tailwind turns
// a copied inventory into CSS. A consumer that requires the companion gets its
// inventory copied beside its entry, and the `@source` line the sync printed
// gets a class of that inventory into the compiled stylesheet. The control is
// the same entry without that line: with the library lines alone the class
// stays out, so the line is what carries it. Skips when tailwindcss is not on
// PATH.
func TestCSSCompanionInventoryCompilesWithTailwind(t *testing.T) {
	t.Parallel()

	tailwind, err := exec.LookPath("tailwindcss")
	if err != nil {
		t.Skipf("tailwindcss not on PATH: %v", err)
	}

	root := proofTailwindConsumer(t)
	entry := filepath.Join(root, "css", "app.css")

	compile := func() string {
		output := filepath.Join(t.TempDir(), "styles.css")

		buildErr := exec.CommandContext(t.Context(), tailwind, "--input", entry, "--output", output).Run()
		if buildErr != nil {
			t.Fatalf("tailwindcss: %v", buildErr)
		}

		return readCSSFile(t, output)
	}

	var out bytes.Buffer

	if err := cssSync(root, defaultCSSOptions(), &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	companionLine := proofTailwindSourceLine(t, out.String())
	wired := strings.Replace(readCSSFile(t, entry), "@source ", wiringBlock+"@source ", 1)

	// The control carries the library lines only: the copied inventory sits
	// beside the entry, but nothing scans it.
	writeCSSFile(t, entry, wired)

	withoutLine := compile()
	if !strings.Contains(withoutLine, ".text-center") {
		t.Fatalf("the consumer's own class is missing from the control, so the compile proof is blind:\n%s",
			withoutLine)
	}

	if strings.Contains(withoutLine, proofTailwindSelector) {
		t.Errorf("%s is in the stylesheet although the entry does not scan the companion inventory; "+
			"the control cannot show that the line carries the class", proofTailwindSelector)
	}

	writeCSSFile(t, entry, wired+companionLine+"\n")

	withLine := compile()
	if !strings.Contains(withLine, proofTailwindSelector) {
		t.Errorf("%s is missing from the compiled stylesheet although the entry carries the line the sync "+
			"printed (%s)", proofTailwindSelector, companionLine)
	}
}
