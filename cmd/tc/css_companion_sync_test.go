package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// companionSyncHintPrefix opens the line `tc css sync` prints for a copy
	// that no entry scans yet.
	companionSyncHintPrefix = "tc css: add this line to your Tailwind entry (the classes of "
	// companionSyncHint is that line whole, pinned by the documentation, so the tests match all of it.
	companionSyncHint = companionSyncHintPrefix + proofTailwindCompanionModule + `): @source "./` +
		proofTailwindInventoryName + `";` + "\n"
	// companionSyncNextInventory is what a later companion release ships: the fixture inventory and one class more.
	companionSyncNextInventory = proofTailwindInventory + "appshell-next\n"
	// companionSyncOwnFile is a file of the consumer's own at the target, without a tc css stamp.
	companionSyncOwnFile = "/* mine */\n.appshell-mine {}\n"
	// companionSyncGoToolMessage opens the error of a sync that finds no go binary.
	companionSyncGoToolMessage = "tc needs the Go tool on PATH"
)

// companionSyncConsumer is a project `tc css sync` copies a companion inventory for, plus the
// places a test looks at: root is the consumer's module, fixture the local module its go.mod
// replaces the companion with, entry the Tailwind entry, and target the copy beside it.
type companionSyncConsumer struct {
	root    string
	fixture string
	entry   string
	target  string
}

// newCompanionSyncConsumer builds the smallest consumer whose companion the go tool resolves
// offline, in the shape of proofTailwindConsumer: go.mod requires the library and the companion
// at version and replaces both with fixture modules written at run time, so `go list -m` needs
// no module cache, go.sum or network. Unlike proofTailwindConsumer it hands the companion fixture
// out, because a sync test changes or removes that module's inventory.
func newCompanionSyncConsumer(t *testing.T, version string) companionSyncConsumer {
	t.Helper()

	root := t.TempDir()
	fixture := proofTailwindFixtureModule(t, proofTailwindCompanionModule)
	writeCSSFile(t, filepath.Join(fixture, proofTailwindInventoryName), proofTailwindInventory)
	writeCSSFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27\n\nrequire (\n\t"+
		libraryModulePath+" "+libraryVersion()+"\n\t"+proofTailwindCompanionModule+" "+version+"\n)\n\n"+
		"replace "+libraryModulePath+" => "+proofTailwindFixtureModule(t, libraryModulePath)+"\n\n"+
		"replace "+proofTailwindCompanionModule+" => "+fixture+"\n")
	writeCSSFile(t, filepath.Join(root, "css", starterEntryName), consumerEntry)

	return companionSyncConsumer{
		root:    root,
		fixture: fixture,
		entry:   filepath.Join(root, "css", starterEntryName),
		target:  filepath.Join(root, "css", proofTailwindInventoryName),
	}
}

// companionSyncRun runs `tc css sync` on the consumer, with force as the flag says, and returns
// what it printed. A failing sync ends the test; tests that expect the failure call cssSync themselves.
func companionSyncRun(t *testing.T, consumer companionSyncConsumer, force bool) string {
	t.Helper()

	opts := defaultCSSOptions()
	opts.force = force

	var out bytes.Buffer

	if err := cssSync(consumer.root, opts, &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	return out.String()
}

// companionSyncCopy is the copy `tc css sync` writes for the companion at version: the stamp line,
// naming the module and the version, above the inventory. Tests compare a copy with it, or pre-write one.
func companionSyncCopy(version, inventory string) string {
	return "# " + companionStampMarker + proofTailwindCompanionModule + " " + version +
		" (owned by the module named above, do not edit; regenerate with: " + syncCommand + ")\n" + inventory
}

// companionSyncExpectNothingWritten fails when a run that did not complete left a library file or
// the copy behind. ownFile says that the consumer's own file sits at the target and may stay there.
func companionSyncExpectNothingWritten(t *testing.T, consumer companionSyncConsumer, ownFile bool) {
	t.Helper()

	directory := filepath.Dir(consumer.entry)

	for _, file := range libraryFiles {
		if _, err := os.Stat(filepath.Join(directory, file.name)); err == nil {
			t.Errorf("%s was written although the run did not complete", file.name)
		}
	}

	if _, err := os.Stat(consumer.target); !ownFile && err == nil {
		t.Errorf("the companion copy was written although the run did not complete")
	}
}

// TestCSSCompanionSyncWritesStampedCopy proves the first `tc css sync` on a consumer that requires
// the companion, through the real entry: the go tool resolves the companion to the local fixture,
// its inventory is copied beside the entry with the stamp naming module and version above it, the
// output carries the `wrote` line and the `@source` line in the exact form the documentation pins,
// and `tc css check` passes once the entry carries the lines the sync printed.
func TestCSSCompanionSyncWritesStampedCopy(t *testing.T) {
	t.Parallel()

	consumer := newCompanionSyncConsumer(t, proofTailwindCompanionVersion)
	out := companionSyncRun(t, consumer, false)

	companionCaseExpect(t, out, consumer.target, []string{"tc: wrote {}\n", companionSyncHint}, nil)

	stamped := companionSyncCopy(proofTailwindCompanionVersion, proofTailwindInventory)
	if content := readCSSFile(t, consumer.target); content != stamped {
		t.Errorf("the copy is not the stamp above the fixture inventory; got:\n%s", content)
	}

	// The entry takes the lines the sync named: the library's two, then the companion's.
	wired := strings.Replace(readCSSFile(t, consumer.entry), "@source ", wiringBlock+"@source ", 1)
	writeCSSFile(t, consumer.entry, wired+proofTailwindSourceLine(t, out)+"\n")

	var check bytes.Buffer

	if failures := cssCheck(consumer.root, defaultCSSOptions(), &check); failures != 0 {
		t.Fatalf("the check fails after a sync whose lines the entry carries (%d):\n%s", failures, check.String())
	}

	companionCaseExpect(t, check.String(), consumer.target,
		[]string{"[pass] a Tailwind entry scans " + proofTailwindInventoryName + " ({})"}, nil)
}

// TestCSSCompanionSyncKeepsOrRefreshesCopy proves what a second `tc css sync` does with the copy it
// finds. A copy that already is the one this run would write is kept, byte for byte. A copy tc css
// wrote for this companion, but from an older inventory or stamp, is written over: the line says
// `refreshed` and names the version the old copy was stamped with.
func TestCSSCompanionSyncKeepsOrRefreshesCopy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// change puts the copy, or the module's inventory, into the state the case names; nil leaves the first copy.
		change func(t *testing.T, consumer companionSyncConsumer)
		// stamped is the version the refreshed line names; "" keeps the copy.
		stamped string
		// inventory is what the copy holds once the second sync ran.
		inventory string
	}{
		{
			name:      "kept: the copy is the one this run would write",
			inventory: proofTailwindInventory,
		},
		{
			name: "refreshed: the module ships a new inventory",
			change: func(t *testing.T, consumer companionSyncConsumer) {
				t.Helper()

				writeCSSFile(t, filepath.Join(consumer.fixture, proofTailwindInventoryName),
					companionSyncNextInventory)
			},
			stamped:   proofTailwindCompanionVersion,
			inventory: companionSyncNextInventory,
		},
		{
			name: "refreshed: the copy is stamped with an older version",
			change: func(t *testing.T, consumer companionSyncConsumer) {
				t.Helper()

				writeCSSFile(t, consumer.target, companionSyncCopy(companionCaseOlder, companionCaseInventory))
			},
			stamped:   companionCaseOlder,
			inventory: proofTailwindInventory,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			consumer := newCompanionSyncConsumer(t, proofTailwindCompanionVersion)
			companionSyncRun(t, consumer, false)

			if test.change != nil {
				test.change(t, consumer)
			}

			before, out := readCSSFile(t, consumer.target), companionSyncRun(t, consumer, false)

			want, other := "tc: kept {}\n", "tc: refreshed {}\n"

			if test.stamped != "" {
				want, other = "tc: refreshed {} (was stamped "+test.stamped+")\n", "tc: kept {}\n"
			}

			companionCaseExpect(t, out, consumer.target, []string{want}, []string{"tc: wrote {}\n", other})

			// A kept copy must also be byte-identical to the one the first sync wrote.
			after := readCSSFile(t, consumer.target)
			if after != companionSyncCopy(proofTailwindCompanionVersion, test.inventory) ||
				(test.stamped == "" && after != before) {
				t.Errorf("copy after the second sync differs (case stamped %q); before:\n%s\nafter:\n%s",
					test.stamped, before, after)
			}
		})
	}
}

// TestCSSCompanionSyncRefusesUnstampedFile proves the sync is all or nothing when a file of the
// consumer's own sits where the copy goes: it differs from what the sync would write and carries no
// tc css stamp, so it may hold classes of the consumer's own. The run fails with an error that says
// `refusing to overwrite`, names the file and the --force flag, before it writes a single file; with
// --force the same consumer's sync writes over it.
func TestCSSCompanionSyncRefusesUnstampedFile(t *testing.T) {
	t.Parallel()

	consumer := newCompanionSyncConsumer(t, proofTailwindCompanionVersion)
	writeCSSFile(t, consumer.target, companionSyncOwnFile)

	err := cssSync(consumer.root, defaultCSSOptions(), &bytes.Buffer{})
	if err == nil {
		t.Fatalf("cssSync must refuse the file of the consumer's own at %s", consumer.target)
	}

	companionCaseExpect(t, err.Error(), consumer.target,
		[]string{"refusing to overwrite {}", "--force", proofTailwindCompanionModule}, nil)

	if content := readCSSFile(t, consumer.target); content != companionSyncOwnFile {
		t.Errorf("the refused run changed the file of the consumer's own; got:\n%s", content)
	}

	companionSyncExpectNothingWritten(t, consumer, true)

	forced := companionSyncRun(t, consumer, true)
	companionCaseExpect(t, forced, consumer.target, []string{"tc: wrote {}\n"}, []string{"refusing to overwrite"})

	companionCaseExpect(t, readCSSFile(t, consumer.target), consumer.target,
		[]string{companionSyncCopy(proofTailwindCompanionVersion, proofTailwindInventory)}, nil)
}

// TestCSSCompanionSyncNotesMissingInventory proves the two cases in which a consumer requires the
// companion but nothing is there to copy: go.mod pins a version older than the one that ships the
// inventory, or the module tree the pin resolves to carries no inventory. The sync neither fails nor
// copies, says what to do instead (upgrade the pin, or use the vendored layout) and prints no hint line.
func TestCSSCompanionSyncNotesMissingInventory(t *testing.T) {
	t.Parallel()

	companion := companionCaseUnderTest(t)

	tests := []struct {
		name string
		// pin is the version go.mod requires of the companion.
		pin string
		// drop removes the inventory from the fixture module before the sync.
		drop bool
		// want are fragments of the note, one tc: line; "{}" is the fixture directory.
		want []string
	}{
		{
			name: "pinned below the version that ships the inventory",
			pin:  companionCaseOlder,
			want: []string{
				"tc: " + companion.modulePath + " " + companionCaseOlder + " ships no " + companion.inventoryName +
					" (it ships from " + companion.shipsFrom + "), so nothing was copied; upgrade with: go get " +
					companion.modulePath + "@" + companion.shipsFrom + "\n",
			},
		},
		{
			name: "the module tree carries no inventory",
			pin:  companion.shipsFrom,
			drop: true,
			want: []string{
				"tc: go.mod pins " + companion.modulePath + " " + companion.shipsFrom + ", a version that ships " +
					companion.inventoryName + ", but the module tree it resolves to ({}) carries none",
				"so nothing was copied. The vendored layout (ADR-0050) is the way out: run go mod vendor",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			consumer := newCompanionSyncConsumer(t, test.pin)

			if test.drop {
				if err := os.Remove(filepath.Join(consumer.fixture, proofTailwindInventoryName)); err != nil {
					t.Fatalf("remove the fixture inventory: %v", err)
				}
			}

			out := companionSyncRun(t, consumer, false)
			companionCaseExpect(t, out, consumer.fixture, test.want,
				[]string{companionSyncHintPrefix, `@source "./` + companion.inventoryName + `";`})

			if _, err := os.Stat(consumer.target); err == nil {
				t.Errorf("a copy was written although nothing was there to copy")
			}
		})
	}
}

// TestCSSCompanionSyncNeedsGoTool proves that a sync which must resolve the companion needs the Go
// tool on PATH and says so: with PATH naming an empty directory, `tc css sync` fails with the
// message that opens `tc needs the Go tool on PATH`, and it writes nothing, because the lookup
// runs while the plan is made. It is the one test of the file that does not call t.Parallel(): it
// replaces PATH, which the other tests of the package use to find the go tool, so t.Setenv
// restores it before the parallel tests run go again.
func TestCSSCompanionSyncNeedsGoTool(t *testing.T) {
	consumer := newCompanionSyncConsumer(t, proofTailwindCompanionVersion)
	t.Setenv("PATH", t.TempDir())

	err := cssSync(consumer.root, defaultCSSOptions(), &bytes.Buffer{})
	if err == nil || !strings.HasPrefix(err.Error(), companionSyncGoToolMessage) {
		t.Fatalf("a sync without the go tool must fail with a message that starts %q; got %v",
			companionSyncGoToolMessage, err)
	}

	companionSyncExpectNothingWritten(t, consumer, false)
}

// TestCSSCompanionSyncIgnoresConsumerWithoutCompanion proves that the
// companion half leaves a project that requires none of it alone: the plan
// holds no pin, action or note, and `tc css sync` prints no line that names
// the companion, so its output stays what it was before companions existed.
func TestCSSCompanionSyncIgnoresConsumerWithoutCompanion(t *testing.T) {
	t.Parallel()

	companion := companionCaseUnderTest(t)
	root := newCSSConsumer(t, libraryVersion())

	plan, err := planCompanionFiles(root, filepath.Join(root, "css"), false)
	if err != nil {
		t.Fatalf("planCompanionFiles: %v", err)
	}

	if len(plan.pins) != 0 || len(plan.actions) != 0 || len(plan.notes) != 0 {
		t.Errorf("a consumer that requires no companion plans %+v, want nothing", plan)
	}

	// Only root matters to the sync of a consumer without a companion.
	out := companionSyncRun(t, companionSyncConsumer{root: root}, false)
	companionCaseExpect(t, out, "",
		[]string{"tc: wrote " + filepath.Join(root, "css", corpusName)},
		[]string{companion.modulePath, companion.inventoryName, companionSyncHintPrefix})
}
