//nolint:gosec // CLI plumbing: the copy it reads and the entries it stats are the consumer's own tree
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The check half of the companion mechanism css_companion.go describes: `tc css
// check` verifies that the Tailwind build reaches every companion go.mod
// requires. It never runs the Go tool.

// checkCompanions verifies that the Tailwind build reaches every companion
// go.mod requires and returns the number of failures. A companion that is
// wired right prints one line; each condition that fails is a finding of its
// own, with the fix that resolves it. A project that requires no companion
// prints nothing; an unreadable go.mod is the library's own pin check's
// finding. In the vendored layout the module tree carries the classes, so the
// inventory and the version that ships it play no part there: the tree itself
// is verified instead (checkCompanionVendored).
// An entry that names the companion's vendor directory puts the companion in
// the vendored layout whatever the wiring says: the library legs leave
// wiring.libraryDirectory empty for an entry that scans only that directory,
// and report the missing library scan themselves.
func checkCompanions(root string, entries []string, directory string, wiring cssWiring, out io.Writer) int {
	pins, err := requiredCompanions(root)
	if err != nil {
		return 0
	}

	failures := 0

	for _, pin := range pins {
		modulePath := pin.companion.modulePath
		scanned := entryReaches(entries, func(reference string) bool {
			return isVendoredCompanionPath(reference, modulePath)
		})

		vendored := scanned || wiring.libraryDirectory != "" || wiring.missingVendor
		if !vendored {
			failures += checkCompanionSynced(out, pin, entries, directory)

			continue
		}

		failures += checkCompanionVendored(out, pin, entries)
	}

	return failures
}

// checkCompanionSynced reports whether the copied inventory exists, is
// stamped with the pinned version and is scanned by an entry. A version
// older than the one that ships the inventory cannot pass, so it is told
// apart from a missing copy.
func checkCompanionSynced(out io.Writer, pin companionPin, entries []string, directory string) int {
	modulePath := pin.companion.modulePath
	target := filepath.Join(directory, pin.companion.inventoryName)
	label := pin.companion.inventoryName + " (" + target + ")"

	if !versionAtLeast(pin.version, pin.companion.shipsFrom) {
		return cssReport(out, "go.mod pins "+modulePath+" at "+pin.version+", which ships no "+
			pin.companion.inventoryName, false,
			"upgrade to "+pin.companion.shipsFrom+": earlier versions ship no class inventory, so these classes "+
				"cannot reach Tailwind (go get "+modulePath+"@"+pin.companion.shipsFrom+")")
	}

	existing, err := os.ReadFile(target)
	if errors.Is(err, os.ErrNotExist) {
		return cssReport(out, label+" present", false, syncCommand)
	}

	if err != nil {
		return cssReport(out, label+" readable", false, err.Error())
	}

	stampedModule, stamped := companionStamp(existing)

	switch {
	case stampedModule != modulePath:
		return cssReport(out, label+" carries no tc css stamp", false,
			"if it holds classes of your own, move them to a file of your own; then run `"+syncCommand+" --force`")
	case stamped != pin.version:
		return cssReport(out, label+" is stamped "+stamped+", but go.mod pins "+modulePath+" "+pin.version, false,
			syncCommand)
	}

	scanned := entryReaches(entries, func(reference string) bool { return sameCSSFile(reference, target) })

	return cssReport(out, "a Tailwind entry scans "+label, scanned,
		fmt.Sprintf("@source %q;", entryRelative(entryDirectoryOf(entries), directory)+pin.companion.inventoryName))
}

// checkCompanionVendored verifies a companion in the vendored layout the way
// the library verifies itself, so that a pass means the classes are where
// Tailwind compiles: the companion's directory exists in the vendor tree and
// the vendor/modules.txt above it records the module at exactly the version
// go.mod requires (checkCompanionTree), and an entry scans that directory.
// The scan alone proves nothing: an entry may name a tree that is not there,
// or one that `go mod vendor` did not refresh after a bump.
func checkCompanionVendored(out io.Writer, pin companionPin, entries []string) int {
	modulePath := pin.companion.modulePath
	relative := vendoredCompanionRelative(entries, modulePath)
	directory := filepath.Join(entryDirectoryOf(entries), filepath.FromSlash(relative))

	// The scan repeats the test checkCompanions made, to catch the path it
	// names: that is the directory Tailwind opens, so that is the one to
	// verify (a glob or a single file below the companion starts from it).
	// Without a scan it is the place the fix hint names.
	scanned := entryReaches(entries, func(reference string) bool {
		if !isVendoredCompanionPath(reference, modulePath) {
			return false
		}

		if tree := vendorTreeOf(reference); tree != "" {
			directory = filepath.Join(tree, modulePath)
		}

		return true
	})

	failures := checkCompanionTree(out, pin, directory)

	return failures + cssReport(out, "a Tailwind entry scans "+modulePath+" (vendored)", scanned,
		fmt.Sprintf("@source %q;", relative))
}

// checkCompanionTree verifies the vendored companion itself the way
// checkVendorVersion verifies the vendored library: its directory is in the
// vendor tree, and the modules.txt at the root of that tree records the module
// at exactly the version go.mod requires. Nothing prints while both hold. A
// missing directory is the one finding: `go mod vendor` is the fix for the
// version too, so the version is not asked of a tree that is not there.
func checkCompanionTree(out io.Writer, pin companionPin, directory string) int {
	modulePath := pin.companion.modulePath

	if info, err := os.Stat(directory); err != nil || !info.IsDir() {
		return cssReport(out, "vendor tree carries "+modulePath+" ("+directory+")", false,
			"the directory does not exist here; run `go mod vendor` before Tailwind")
	}

	recorded := vendoredModuleVersion(directory, modulePath)
	if recorded == pin.version {
		return 0
	}

	if recorded == "" {
		recorded = "not listed"
	}

	return cssReport(out, "vendor tree matches the go.mod pin for "+modulePath+" ("+recorded+" vs "+pin.version+")",
		false, "run `go mod vendor`: the vendor tree was not refreshed after the bump")
}

// entryReaches reports whether a path an entry names, directly or through
// the stylesheets it imports, satisfies reached.
func entryReaches(entries []string, reached func(string) bool) bool {
	for _, entry := range entries {
		for _, stylesheet := range stylesheetChain(entry) {
			if slices.ContainsFunc(stylesheetReferences(stylesheet), reached) {
				return true
			}
		}
	}

	return false
}

// sameCSSFile reports whether a path an entry names is the file at target.
// The file system answers, so relative forms, symlinks and a case-insensitive
// file system all agree with what Tailwind opens.
func sameCSSFile(reference, target string) bool {
	referenceInfo, err := os.Stat(reference)
	if err != nil {
		return false
	}

	targetInfo, err := os.Stat(target)

	return err == nil && os.SameFile(referenceInfo, targetInfo)
}

// isVendoredCompanionPath reports whether a path lies in a companion module's
// vendor directory, bounded by slashes the way isVendoredLibraryPath does it.
func isVendoredCompanionPath(path, modulePath string) bool {
	normalized := "/" + filepath.ToSlash(path) + "/"

	return strings.Contains(normalized, "/vendor/"+modulePath+"/")
}

// vendoredCompanionRelative is the companion's vendor directory as a CSS path
// relative to the entry, placed where vendoredLibraryRelative places the
// library: in the vendor tree, or at the conventional spot while no tree
// exists.
func vendoredCompanionRelative(entries []string, modulePath string) string {
	return strings.TrimSuffix(vendoredLibraryRelative(entryDirectoryOf(entries)), libraryModulePath) + modulePath
}

// vendorTreeOf is the vendor tree a path lies in: the nearest ancestor
// directory named vendor, the one whose modules.txt records what is vendored
// below it, found the way vendoredVersions finds it for the library. It is ""
// for a path outside every vendor tree. A glob or a file name at the end of
// the path makes no difference: the walk starts below the tree and stops at
// its root.
func vendorTreeOf(path string) string {
	directory := path

	for range goModSearchDepth {
		if filepath.Base(directory) == vendorDirName {
			return directory
		}

		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}

		directory = parent
	}

	return ""
}

// vendoredModuleVersion is the version vendor/modules.txt records for
// modulePath in the tree a vendored directory lies in; "" when no line names
// it. The `# module version` lines are read the way moduleVersions reads
// them, and a `=> replacement` suffix does not hide one: a replaced companion
// is vendored under its own path, at the version go.mod requires.
func vendoredModuleVersion(directory, modulePath string) string {
	modulesTxt := filepath.Join(vendorTreeOf(directory), "modules.txt")

	for line := range strings.SplitSeq(textFile(modulesTxt), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == "#" && fields[1] == modulePath && isVersionLiteral(fields[2]) {
			return fields[2]
		}
	}

	return ""
}
