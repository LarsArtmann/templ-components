//nolint:err113 // CLI plumbing: messages are printed verbatim (never matched); every path is the consumer's own tree
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The sync half of the companion mechanism css_companion.go describes: `tc css
// sync` plans the copies beside the Tailwind entry, writes them and names the
// `@source` line an entry still needs. Planning and performing are separate
// steps: the plan takes no write action, so a caller settles the companions
// before it writes anything of its own.

// companionPlan is what `tc css sync` does for the companion modules the
// consumer's go.mod requires. planCompanionFiles decides all of it up front
// and performCompanionPlan carries it out.
type companionPlan struct {
	// directory holds the copies.
	directory string
	// pins lists every companion go.mod requires, in table order, the ones
	// nothing is copied for included: a copy that exists may still need its
	// line in an entry.
	pins []companionPin
	// actions are the copies to write or to keep, in table order. A kept copy
	// carries no content, so nothing opens it.
	actions []syncAction
	// notes are the lines printed for the pins nothing is copied for.
	notes []string
}

// emptyCompanionPlan is the plan of a refused run: it holds nothing, so
// performing it by mistake writes and prints nothing.
func emptyCompanionPlan() companionPlan {
	return companionPlan{directory: "", pins: nil, actions: nil, notes: nil}
}

// planCompanionFiles decides everything `tc css sync` does for the companion
// modules the consumer's go.mod requires, so that nothing a run can refuse on
// is left to the moment of writing: an unreadable go.mod, a module the go tool
// cannot name, or a copy that differs, carries no tc css stamp and so may hold
// classes of the consumer's own. The rules are those planLibraryFiles applies
// to library files: an identical copy is kept, a missing copy or one tc css
// wrote for this companion is written, anything else is replaced only with
// force. A pin whose module tree carries no inventory yields a note instead.
// The function takes no write action and prints nothing: the go tool names a
// module's directory (companionDirectories) and files are only read. A caller
// may therefore plan before it writes anything of its own, and a refusal,
// which returns an empty plan and the error, leaves its directory as it found
// it. A project that requires no companion plans nothing, so its output stays
// what it was.
func planCompanionFiles(root, directory string, force bool) (companionPlan, error) {
	pins, err := requiredCompanions(root)
	if err != nil {
		return emptyCompanionPlan(), err
	}

	plan := companionPlan{
		directory: directory, pins: pins,
		actions: make([]syncAction, 0, len(pins)), notes: make([]string, 0, len(pins)),
	}

	if len(pins) == 0 {
		return plan, nil
	}

	dirs, err := companionDirectories(root, pins)
	if err != nil {
		return emptyCompanionPlan(), err
	}

	for _, pin := range pins {
		sourceDirectory, resolved := dirs[pin.companion.modulePath]
		if !resolved {
			plan.notes = append(plan.notes, companionNote(pin, ""))

			continue
		}

		source := filepath.Join(sourceDirectory, pin.companion.inventoryName)

		inventory, err := os.ReadFile(source)
		if errors.Is(err, os.ErrNotExist) {
			plan.notes = append(plan.notes, companionNote(pin, sourceDirectory))

			continue
		}

		if err != nil {
			return emptyCompanionPlan(), fmt.Errorf("read %s: %w", source, err)
		}

		action, err := planCompanionCopy(directory, pin, inventory, force)
		if err != nil {
			return emptyCompanionPlan(), err
		}

		plan.actions = append(plan.actions, action)
	}

	return plan, nil
}

// planCompanionCopy decides what `tc css sync` does with the copy of one
// inventory, by the rules planLibraryFiles applies to a library file: the
// returned action carries the stamped bytes to write, or no content when the
// copy on disk already is the one this run would write.
func planCompanionCopy(directory string, pin companionPin, inventory []byte, force bool) (syncAction, error) {
	stamp := "# " + companionStampMarker + pin.companion.modulePath + " " + pin.version +
		" (owned by the module named above, do not edit; regenerate with: " + syncCommand + ")\n"
	action := syncAction{
		verb: "wrote", target: filepath.Join(directory, pin.companion.inventoryName), version: "",
		content: append([]byte(stamp), inventory...),
	}

	existing, readErr := os.ReadFile(action.target)

	stampedModule, stampedVersion := companionStamp(existing)

	switch {
	case readErr != nil && !errors.Is(readErr, os.ErrNotExist):
		return action, fmt.Errorf("read %s: %w", action.target, readErr)
	case bytes.Equal(existing, action.content):
		// Already the copy this run would write: keep it, and do not open it.
		action.verb, action.content = "kept", nil
	case errors.Is(readErr, os.ErrNotExist), force:
		// A missing copy, or a forced run: write.
	case stampedModule == pin.companion.modulePath:
		// A copy tc css wrote for this companion: write over it.
		action.verb, action.version = "refreshed", stampedVersion
	default:
		return action, fmt.Errorf(
			"refusing to overwrite %s: it differs from the %s inventory and carries no tc css stamp, "+
				"so it may hold classes of your own. Move those to a file of your own, then re-run with --force",
			action.target, pin.companion.modulePath,
		)
	}

	return action, nil
}

// companionNote explains why nothing was copied for a pin. sourceDirectory is
// the module tree the go tool named for it, or "" when go.mod pins it below
// the version that ships the inventory: there the `go get` that lifts the pin
// is the fix. At or above that version a tree without the file (a replace
// directive onto a checkout, or a version published without it) is not mended
// by upgrading, and the vendored layout is the way out: it scans the module's
// sources and needs no inventory file.
func companionNote(pin companionPin, sourceDirectory string) string {
	if sourceDirectory == "" {
		return fmt.Sprintf("%s %s ships no %s (it ships from %s), so nothing was copied; upgrade with: go get %s@%s",
			pin.companion.modulePath, pin.version, pin.companion.inventoryName, pin.companion.shipsFrom,
			pin.companion.modulePath, pin.companion.shipsFrom)
	}

	return fmt.Sprintf("go.mod pins %s %s, a version that ships %s, but the module tree it resolves to (%s) "+
		"carries none, so nothing was copied. The vendored layout (ADR-0050) is the way out: run go mod "+
		"vendor, then add an @source line for the module's vendor directory",
		pin.companion.modulePath, pin.version, pin.companion.inventoryName, sourceDirectory)
}

// performCompanionPlan carries a plan out and decides nothing that can refuse:
// only a failed write returns an error. It writes each copy the plan decided,
// the way cssSync writes a library file: a kept copy, whose content is nil, is
// never opened, and a written copy is replaced by one os.WriteFile of the full
// content. It prints a line per copy and per note, then names the `@source`
// line an entry still needs, for every copy that exists once it ran: nothing
// copied means nothing to reference. The caller resolved the entries and
// created the directory.
func performCompanionPlan(plan companionPlan, entries []string, out io.Writer) error {
	for _, action := range plan.actions {
		if action.content != nil {
			if err := os.WriteFile(action.target, action.content, 0o600); err != nil {
				return fmt.Errorf("write %s: %w", action.target, err)
			}
		}

		note := ""
		if action.version != "" {
			note = " (was stamped " + action.version + ")"
		}

		fmt.Fprintf(out, "tc: %s %s%s\n", action.verb, action.target, note)
	}

	for _, note := range plan.notes {
		fmt.Fprintf(out, "tc: %s\n", note)
	}

	for _, pin := range plan.pins {
		target := filepath.Join(plan.directory, pin.companion.inventoryName)
		if _, err := os.Stat(target); err == nil &&
			!entryReaches(entries, func(reference string) bool { return sameCSSFile(reference, target) }) {
			line := entryRelative(entryDirectoryOf(entries), plan.directory) + pin.companion.inventoryName
			fmt.Fprintf(out, "tc css: add this line to your Tailwind entry (the classes of %s): "+
				"@source %q;\n", pin.companion.modulePath, line)
		}
	}

	return nil
}
