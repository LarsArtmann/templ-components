package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// companionCaseInventory is the class inventory the tests copy beside the
	// entry: two classes no library file names.
	companionCaseInventory = "appshell-drawer\nappshell-topbar\n"
	// companionCaseOlder is a version older than the one that ships the
	// inventory: go.mod pins it below the floor, or a stale vendor tree
	// records it.
	companionCaseOlder = "v0.1.0"
	// companionCaseNewer is a version go.mod does not pin: a copy stamped
	// with it drifted from the pin.
	companionCaseNewer = "v0.2.0"
)

// companionCaseSynced is a consumer in the synced layout that requires the
// companion: the project, its options, the entry and the copied inventory.
type companionCaseSynced struct {
	root   string
	opts   cssOptions
	entry  string
	target string
}

// companionCaseUnderTest is the companion these tests require: the first row
// of companionModules, read by its fields so that go.mod, the copy and the
// expected findings always name the module the code looks up.
func companionCaseUnderTest(t *testing.T) companionModule {
	t.Helper()

	if len(companionModules) == 0 {
		t.Fatalf("companionModules lists no companion")
	}

	return companionModules[0]
}

// companionCaseRequire adds the companion to the consumer's go.mod the way
// `go get` writes it: a require line below the block newCSSConsumer wrote. The
// check only reads the pin, so the module needs neither a replacement nor a
// go.sum.
func companionCaseRequire(t *testing.T, root, version string) {
	t.Helper()

	companion := companionCaseUnderTest(t)
	goMod := filepath.Join(root, "go.mod")
	writeCSSFile(t, goMod, readCSSFile(t, goMod)+"\nrequire "+companion.modulePath+" "+version+"\n")
}

// companionCaseScanLine is the `@source` line an entry needs to scan path,
// the line the check names in a fix hint.
func companionCaseScanLine(path string) string {
	return "@source \"" + path + "\";\n"
}

// companionCaseCopy writes the companion inventory beside the entry in the
// form `tc css sync` writes it: the stamp line naming the module and the
// version above the module's classes. The check never runs the Go tool, so the
// tests write the copy instead of resolving a module.
func companionCaseCopy(t *testing.T, consumer companionCaseSynced, version string) {
	t.Helper()

	companion := companionCaseUnderTest(t)
	writeCSSFile(t, consumer.target, "# "+companionStampMarker+companion.modulePath+" "+version+
		" (owned by the module named above, do not edit)\n"+companionCaseInventory)
}

// companionCaseSyncedConsumer is a consumer in the synced layout that requires
// the companion at version, with the copy beside the entry and an entry that
// scans it: the smallest project whose check passes on the companion. The
// library files are syncedWiredConsumer's.
func companionCaseSyncedConsumer(t *testing.T, version string) companionCaseSynced {
	t.Helper()

	companion := companionCaseUnderTest(t)
	root, opts := syncedWiredConsumer(t)
	companionCaseRequire(t, root, version)

	consumer := companionCaseSynced{
		root:   root,
		opts:   opts,
		entry:  filepath.Join(root, "css", starterEntryName),
		target: filepath.Join(root, "css", companion.inventoryName),
	}
	companionCaseCopy(t, consumer, version)
	writeCSSFile(t, consumer.entry, strings.Replace(readCSSFile(t, consumer.entry), "@source ",
		companionCaseScanLine("./"+companion.inventoryName)+"@source ", 1))

	return consumer
}

// companionCaseExpect fails when the report lacks a wanted fragment or carries
// an absent one. "{}" in a fragment stands for subject: the path a finding
// names, which only the case knows.
func companionCaseExpect(t *testing.T, report, subject string, want, absent []string) {
	t.Helper()

	for _, fragment := range want {
		wanted := strings.ReplaceAll(fragment, "{}", subject)
		if !strings.Contains(report, wanted) {
			t.Errorf("the report lacks %q:\n%s", wanted, report)
		}
	}

	for _, fragment := range absent {
		unwanted := strings.ReplaceAll(fragment, "{}", subject)
		if strings.Contains(report, unwanted) {
			t.Errorf("the report must not say %q:\n%s", unwanted, report)
		}
	}
}

// TestCSSCompanionCheckSyncedLayout covers `tc css check` on a consumer that
// requires the companion and reads a synced copy: the copy must exist, carry
// the stamp of the version go.mod pins and be scanned by an entry. Each case
// starts from a consumer that passes and changes one thing. The check compares
// the stamp, never the body: by design it does not run the Go tool, so the
// module's inventory is not its to compare, and `tc css sync` is what rewrites
// a copy it stamped.
func TestCSSCompanionCheckSyncedLayout(t *testing.T) {
	t.Parallel()

	companion := companionCaseUnderTest(t)

	tests := []struct {
		name string
		// pin is the version go.mod requires; "" is the one that ships the inventory.
		pin string
		// drift is how the case changes the passing consumer before the check.
		drift    func(t *testing.T, consumer companionCaseSynced)
		failures int
		// uncopied is whether no copy may exist beside the entry.
		uncopied bool
		// want and absent hold the distinctive words of the findings; "{}" stands for the copied inventory's label.
		want   []string
		absent []string
	}{
		{
			name: "present and scanned",
			want: []string{"a Tailwind entry scans {}"},
		},
		{
			name: "copy absent",
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				if err := os.Remove(consumer.target); err != nil {
					t.Fatalf("remove the companion copy: %v", err)
				}
			},
			failures: 1,
			want:     []string{"{} present", syncCommand},
		},
		{
			name: "no entry scans the copy",
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				line := companionCaseScanLine("./" + companion.inventoryName)
				writeCSSFile(t, consumer.entry, strings.Replace(readCSSFile(t, consumer.entry), line, "", 1))
			},
			failures: 1,
			want: []string{
				"a Tailwind entry scans {}",
				`@source "./` + companion.inventoryName + `";`,
			},
		},
		{
			name: "stamped with another version than go.mod pins",
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				companionCaseCopy(t, consumer, companionCaseNewer)
			},
			failures: 1,
			want: []string{
				"{} is stamped " + companionCaseNewer + ", but go.mod pins " + companion.modulePath + " " +
					companion.shipsFrom,
				syncCommand,
			},
		},
		{
			name: "no stamp",
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				writeCSSFile(t, consumer.target, "/* mine */\n.appshell-mine {}\n")
			},
			failures: 1,
			want: []string{
				"{} carries no tc css stamp",
				"move them to a file of your own",
				syncCommand + " --force",
			},
		},
		{
			// The check reads the stamp, never the body: it does not run the Go
			// tool, so the module's inventory is not its to compare. `tc css
			// sync` is what rewrites a copy it stamped.
			name: "body edited under an intact stamp",
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				writeCSSFile(t, consumer.target, readCSSFile(t, consumer.target)+"appshell-extra\n")
			},
			want: []string{"a Tailwind entry scans {}"},
		},
		{
			name: "pinned below the version that ships the inventory",
			pin:  companionCaseOlder,
			drift: func(t *testing.T, consumer companionCaseSynced) {
				t.Helper()

				if err := os.Remove(consumer.target); err != nil {
					t.Fatalf("remove the companion copy: %v", err)
				}
			},
			failures: 1,
			uncopied: true,
			want: []string{
				"go.mod pins " + companion.modulePath + " at " + companionCaseOlder + ", which ships no " +
					companion.inventoryName,
				"upgrade to " + companion.shipsFrom,
				"go get " + companion.modulePath + "@" + companion.shipsFrom,
			},
			absent: []string{"a Tailwind entry scans {}"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			pin := test.pin
			if pin == "" {
				pin = companion.shipsFrom
			}

			consumer := companionCaseSyncedConsumer(t, pin)

			if test.drift != nil {
				test.drift(t, consumer)
			}

			var out bytes.Buffer

			failures := cssCheck(consumer.root, consumer.opts, &out)
			if failures != test.failures {
				t.Errorf("failures = %d, want %d:\n%s", failures, test.failures, out.String())
			}

			label := companion.inventoryName + " (" + consumer.target + ")"

			companionCaseExpect(t, out.String(), label, test.want, test.absent)

			if test.uncopied {
				if _, err := os.Stat(consumer.target); err == nil {
					t.Errorf("a pin below the version that ships the inventory leaves no copy beside the entry")
				}
			}
		})
	}

	t.Run("companion not required", func(t *testing.T) {
		t.Parallel()

		root, opts := syncedWiredConsumer(t)

		var out bytes.Buffer

		failures := cssCheck(root, opts, &out)
		if failures != 0 || strings.Contains(out.String(), companion.inventoryName) ||
			strings.Contains(out.String(), companion.modulePath) {
			t.Errorf("a consumer that requires no companion must pass without a companion line (failures = %d):\n%s",
				failures, out.String())
		}
	})
}

// TestCSSCompanionVersionAtLeast covers the comparison behind the floor the
// companion table names: below it a pin ships no inventory, so nothing is
// copied and the check fails; at it or above, both proceed.
func TestCSSCompanionVersionAtLeast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		version string
		floor   string
		want    bool
	}{
		{name: "at the floor", version: "v0.1.1", floor: "v0.1.1", want: true},
		{name: "newer patch", version: "v0.1.2", floor: "v0.1.1", want: true},
		{name: "newer minor", version: "v0.2.0", floor: "v0.1.1", want: true},
		{name: "older patch", version: "v0.1.0", floor: "v0.1.1", want: false},
		{name: "missing part counts as zero", version: "v0.1", floor: "v0.1.1", want: false},
		{name: "floor with a missing part", version: "v0.1.1", floor: "v0.1", want: true},
		{name: "pre-release sorts below the release", version: "v0.1.1-rc1", floor: "v0.1.1", want: false},
		{name: "release sorts above a pre-release floor", version: "v0.1.1", floor: "v0.1.1-rc1", want: true},
		{name: "newer pre-release", version: "v0.1.2-rc1", floor: "v0.1.1", want: true},
		{name: "build metadata is ignored", version: "v0.1.1+incompatible", floor: "v0.1.1", want: true},
		{name: "pseudo-version", version: "v0.1.2-0.20260101000000-000000000000", floor: "v0.1.1", want: true},
		{name: "unparsable version", version: "latest", floor: "v0.1.1", want: false},
		{name: "empty version", version: "", floor: "v0.1.1", want: false},
		{name: "unparsable part", version: "v0.x.1", floor: "v0.1.1", want: false},
		{name: "fourth part", version: "v0.1.1.1", floor: "v0.1.1", want: false},
		{name: "unparsable floor", version: "v0.1.1", floor: "later", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := versionAtLeast(test.version, test.floor); got != test.want {
				t.Errorf("versionAtLeast(%q, %q) = %v, want %v", test.version, test.floor, got, test.want)
			}
		})
	}
}
