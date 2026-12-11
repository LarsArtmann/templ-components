//nolint:err113 // CLI plumbing: messages are printed verbatim (never matched); the go command only names a module of the static table
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A companion module renders templ-components and ships classes of its own,
// so its classes must reach the consumer's Tailwind build as well. The list
// is companionModules, today one row: github.com/larsartmann/go-appkit/appshell
// ships appshell-classes.txt from v0.1.1.
//
// A companion is resolved in the CONSUMER's module, never in this tree: its
// go.mod names the module, `go list -m` names the directory, so the inventory
// comes from the tree the consumer's own build compiles (the vendored layout
// is the exception: go names no directory there, so tc asks it once more,
// read-only, for the pinned version's directory). `tc css sync` copies
// it beside the entry with a stamp naming module and version. `tc css check`
// fails in the synced layout on a missing, drifted or unscanned copy, and in
// the vendored layout on an entry that does not scan the companion's vendor
// directory. `tc init` cannot scaffold a foreign module's file: it runs
// before a go.mod requires anything.

const (
	// companionStampMarker opens the stamp line of a copied companion inventory.
	// It shares only `tc:sync ` with stampMarker, so splitStamp never takes a
	// companion copy for a library file.
	companionStampMarker = "tc:sync companion "
	// versionPartCount is how many numeric parts a Go version has; a version
	// with fewer compares as if the missing parts were zero.
	versionPartCount = 3
	// goLookupTimeout is how long a lookup waits for the Go tool to answer.
	// A `go list` that stalls on a module proxy or a sum database must not
	// hang `tc css sync`; nothing in the lookup waits on the user, so the wait
	// is bounded rather than left to the network.
	goLookupTimeout = 30 * time.Second
)

// companionModule is a module whose utility classes a consumer's Tailwind
// build needs besides the library's: modulePath ships inventoryName, a class
// inventory beside its packages, from shipsFrom on.
type companionModule struct {
	modulePath    string
	inventoryName string
	shipsFrom     string
}

// companionModules lists every companion with the inventory it ships.
//
//nolint:gochecknoglobals // static table, the companion half of tc css
var companionModules = []companionModule{
	{
		modulePath:    "github.com/larsartmann/go-appkit/appshell",
		inventoryName: "appshell-classes.txt",
		shipsFrom:     "v0.1.1",
	},
}

// companionPin is a companion the consumer's go.mod requires, at the version
// it requires.
type companionPin struct {
	companion companionModule
	version   string
}

// requiredCompanions lists the companion modules the consumer's go.mod
// requires, in table order. Without a go.mod nothing is required: the
// library's own pin check reports the missing file.
func requiredCompanions(root string) ([]companionPin, error) {
	goModPath, found := findGoMod(root)
	if !found {
		return []companionPin{}, nil
	}

	content, err := os.ReadFile(goModPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", goModPath, err)
	}

	pins := make([]companionPin, 0, len(companionModules))

	for _, companion := range companionModules {
		version, required := requireVersion(string(content), companion.modulePath)
		if !required {
			continue
		}

		pins = append(pins, companionPin{companion: companion, version: version})
	}

	return pins, nil
}

// companionDirectories resolves each pinned companion to the directory the
// consumer's module graph gives it: a module cache copy, or the directory a
// local replacement names. A plain `go list -m` answers; in the vendored
// layout it names no directory, so the lookup is repeated there once in
// module mode, which never writes go.mod or go.sum. Only sync calls it, so
// `tc css check` works without the Go tool. A pin older than the version that
// ships the inventory gets no entry, because nothing is copied from it.
func companionDirectories(root string, pins []companionPin) (map[string]string, error) {
	dirs := make(map[string]string, len(pins))

	for _, pin := range pins {
		if !versionAtLeast(pin.version, pin.companion.shipsFrom) {
			continue
		}

		modulePath := pin.companion.modulePath

		directory, err := resolveCompanionDirectory(root, modulePath)
		if err != nil {
			return nil, err
		}

		if directory == "" {
			return nil, fmt.Errorf("go list -m %s named no directory; run `go mod download %s` first", modulePath,
				modulePath)
		}

		dirs[modulePath] = directory
	}

	return dirs, nil
}

// resolveCompanionDirectory runs the lookup of one companion: a plain
// `go list -m` answers, in go's default mode. The vendored layout is the
// exception: go answers from the vendor directory and names no directory
// there, so the lookup is repeated once in module mode, read-only.
func resolveCompanionDirectory(root, modulePath string) (string, error) {
	directory, err := goModuleDirectory(root, modulePath, "")
	if err != nil {
		return "", err
	}

	if directory != "" || !hasVendorTree(root) {
		return directory, nil
	}

	return goModuleDirectory(root, modulePath, "readonly")
}

// goModuleDirectory is the directory `go list -m` names for modulePath in the
// consumer's module at root, "" when go names none. mod is the -mod value the
// call carries, "" for go's default mode. A lookup passes readonly only: it
// bypasses the vendor directory as mod does, but `go list -m` in mod mode
// writes the requirements back to go.mod and go.sum, where readonly mode
// fails instead of writing either. The lookup needs the Go tool on PATH and
// errors when it is missing. It gives up after goLookupTimeout, 30 seconds,
// so a stalled module proxy or sum database cannot hang the command.
func goModuleDirectory(root, modulePath, mod string) (string, error) {
	if _, err := exec.LookPath("go"); err != nil {
		return "", fmt.Errorf(
			"tc needs the Go tool on PATH because it resolves companion modules inside your module: %w", err,
		)
	}

	lookup := "go list -m " + modulePath
	args := []string{"list", "-m"}

	if mod != "" {
		lookup = "go list -m -mod=" + mod + " " + modulePath
		args = append(args, "-mod="+mod)
	}

	args = append(args, "-f", "{{.Dir}}", modulePath)

	ctx, cancel := context.WithTimeout(context.Background(), goLookupTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, "go", args...)
	command.Dir = root
	command.Env = goLookupEnv()

	output, err := command.Output()
	if err != nil && ctx.Err() != nil {
		return "", fmt.Errorf(
			"%s: the Go tool did not answer within %s; check your module proxy and sum database, then re-run",
			lookup, goLookupTimeout,
		)
	}

	if err != nil {
		return "", fmt.Errorf("%s: %w%s; run `go mod download %s` first", lookup, err, goStderr(err), modulePath)
	}

	return strings.TrimSpace(string(output)), nil
}

// hasVendorTree reports whether the consumer's module has a vendor directory.
// Go then answers `go list -m` from it and names no directory for a module, a
// local replacement included.
func hasVendorTree(root string) bool {
	goModPath, found := findGoMod(root)
	if !found {
		return false
	}

	info, err := os.Stat(filepath.Join(filepath.Dir(goModPath), vendorDirName))

	return err == nil && info.IsDir()
}

// goLookupEnv is the environment for the go command of a lookup: nil, so that
// it inherits the consumer's, unless GOFLAGS carries a -mod setting; it then
// returns that environment with the setting dropped. The documented
// invocation runs tc under GOFLAGS=-mod=mod (syncCommand) and a go command
// inherits it, which would put every lookup in mod mode, where `go list -m`
// rewrites go.mod and go.sum.
func goLookupEnv() []string {
	env := os.Environ()

	for index, entry := range env {
		name, value, found := strings.Cut(entry, "=")
		if !found || name != "GOFLAGS" || !strings.Contains(value, "-mod") {
			continue
		}

		env[index] = "GOFLAGS=" + dropModFlags(value)

		return env
	}

	return nil
}

// dropModFlags removes the -mod entries of a GOFLAGS value, split the way go
// splits it, and leaves the other flags in place.
func dropModFlags(goflags string) string {
	fields := strings.Fields(goflags)
	kept := make([]string, 0, len(fields))

	for _, entry := range fields {
		if name, _, _ := strings.Cut(strings.TrimLeft(entry, "-"), "="); name != "mod" {
			kept = append(kept, entry)
		}
	}

	return strings.Join(kept, " ")
}

// goStderr is what a failed go command printed: ": " and its stderr on one
// line, "" when it printed nothing. That message names the cause (a module
// the cache lacks, a go.sum that wants an entry) where `exit status 1` does
// not.
func goStderr(err error) string {
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	if !ok || len(exitErr.Stderr) == 0 {
		return ""
	}

	return ": " + strings.Join(strings.Fields(string(exitErr.Stderr)), " ")
}

// companionStamp reads the first line of a copied inventory: the module it
// came from and that module's version, both "" without a companion stamp.
func companionStamp(content []byte) (string, string) {
	first, _, _ := strings.Cut(string(content), "\n")

	rest, found := strings.CutPrefix(first, "# "+companionStampMarker)
	if !found {
		return "", ""
	}

	module, rest, _ := strings.Cut(rest, " ")
	version, _, _ := strings.Cut(rest, " ")

	return module, version
}

// versionAtLeast reports whether a dotted Go version (`v1.28.0`) is floor or
// newer: parts compare numerically, a missing part counts as zero, and a
// pre-release suffix after a hyphen sorts below the release it precedes.
// Anything unparsable is less than the floor.
func versionAtLeast(version, floor string) bool {
	givenBase, givenPre, _ := strings.Cut(version, "-")
	given, givenOK := versionNumbers(givenBase)

	leastBase, leastPre, _ := strings.Cut(floor, "-")

	least, leastOK := versionNumbers(leastBase)
	if !givenOK || !leastOK {
		return false
	}

	for index, number := range least {
		if number != given[index] {
			return number < given[index]
		}
	}

	return givenPre == "" || leastPre != ""
}

// versionNumbers parses the numeric parts of a Go version's release part,
// padded to versionPartCount; an unparsable one reports false.
func versionNumbers(release string) ([versionPartCount]int, bool) {
	base, _, _ := strings.Cut(release, "+")

	var numbers [versionPartCount]int

	for index, part := range strings.Split(strings.TrimPrefix(base, "v"), ".") {
		if index == versionPartCount {
			return numbers, false
		}

		number, err := strconv.Atoi(part)
		if err != nil {
			return numbers, false
		}

		numbers[index] = number
	}

	return numbers, true
}
