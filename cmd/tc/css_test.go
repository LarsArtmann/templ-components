package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const consumerEntry = `@import "tailwindcss" source(none);
@source "../**/*.templ";
@custom-variant dark (&:where(.dark, .dark *));
`

// wiringBlock is what a consumer adds to its entry after the first sync.
const wiringBlock = `@source "./templ-components-classes.txt";
@import "./templ-components.css";
`

// companionWiringLine is the line that lets an entry reach the companion's
// classes in the synced layout.
const companionWiringLine = `@source "./appshell-classes.txt";`

// The companion `tc css` knows (companionModules in css.go) as the consumer
// fixtures name it: the module a go.mod requires, the inventory its package
// directory ships, and the version the fixtures pin.
const (
	companionModulePath    = "github.com/larsartmann/go-appkit/appshell"
	companionInventoryName = "appshell-classes.txt"
	companionVersion       = "v0.1.1"
)

// companionInventoryContent is the class inventory the fixture's companion
// module ships: the header the real file carries, over one class the demo
// stylesheet already compiles, so the fixture adds nothing to that build.
const companionInventoryContent = `# appshell class inventory: GENERATED, do not edit.
# Copy next to your app.css and add: @source "./appshell-classes.txt";

<div class="min-h-40"></div>
`

// newCSSConsumer writes the smallest project `tc css` operates on: a go.mod
// pinning the library, and a Tailwind entry at css/app.css.
func newCSSConsumer(t *testing.T, pin string) string {
	t.Helper()

	root := t.TempDir()
	writeCSSFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27\n\nrequire (\n\t"+
		libraryModulePath+" "+pin+"\n\tgithub.com/a-h/templ v0.3.1118 // indirect\n)\n")
	writeCSSFile(t, filepath.Join(root, "css", "app.css"), consumerEntry)

	return root
}

// syncedWiredConsumer is a project whose library files are synced and wired.
func syncedWiredConsumer(t *testing.T) (string, cssOptions) {
	t.Helper()

	root := newCSSConsumer(t, libraryVersion())
	opts := defaultCSSOptions()

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	entry := filepath.Join(root, "css", "app.css")
	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry), "@source ", wiringBlock+"@source ", 1))

	return root, opts
}

func writeCSSFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readCSSFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(content)
}

// replaceWithModule points a replace directive of root's go.mod at an empty
// module directory, so the go command resolves the module without a network.
func replaceWithModule(t *testing.T, root, modulePath string) string {
	t.Helper()

	directory := filepath.Join(t.TempDir(), "module")
	writeCSSFile(t, filepath.Join(directory, "go.mod"), "module "+modulePath+"\n\ngo 1.27\n")

	goModPath := filepath.Join(root, "go.mod")
	writeCSSFile(t, goModPath, readCSSFile(t, goModPath)+"\nreplace "+modulePath+" => "+directory+"\n")

	return directory
}

// requireCompanion makes root's go.mod require the companion the way a real
// consumer's does: pinned, and replaced to a module directory that ships its
// class inventory.
func requireCompanion(t *testing.T, root string) {
	t.Helper()

	module := replaceWithModule(t, root, companionModulePath)
	writeCSSFile(t, filepath.Join(module, companionInventoryName), companionInventoryContent)

	goModPath := filepath.Join(root, "go.mod")
	writeCSSFile(t, goModPath, readCSSFile(t, goModPath)+"\nrequire "+companionModulePath+" "+companionVersion+"\n")
}

// newCompanionConsumer is newCSSConsumer for a project that renders the
// companion's shell too. `tc css sync` resolves the companion with `go list -m`
// inside this module, so every require of its go.mod is replaced by a module
// directory and resolves without a network once the test switches the go
// command's workspace and proxy off (t.Setenv, which is why these tests
// cannot run in parallel).
func newCompanionConsumer(t *testing.T) string {
	t.Helper()

	root := newCSSConsumer(t, libraryVersion())
	replaceWithModule(t, root, libraryModulePath)
	replaceWithModule(t, root, templModulePath)
	requireCompanion(t, root)

	return root
}

// wiredCompanionConsumer is newCompanionConsumer after a sync whose hints the
// entry took: every library file and the companion inventory are copied and
// scanned.
func wiredCompanionConsumer(t *testing.T) (string, cssOptions) {
	t.Helper()

	root := newCompanionConsumer(t)
	opts := defaultCSSOptions()

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	entry := filepath.Join(root, "css", "app.css")
	wiring := wiringBlock + companionWiringLine + "\n"
	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry), "@source ", wiring+"@source ", 1))

	return root, opts
}

// vendoredCompanionConsumer is vendoredConsumer for a project that requires
// the companion too: its entry scans the companion's vendor directory, which
// exists only when vendored is set (before `go mod vendor` ran, it does not).
func vendoredCompanionConsumer(t *testing.T, vendored bool) string {
	t.Helper()

	root := vendoredConsumer(t, libraryVersion())
	requireCompanion(t, root)

	entry := filepath.Join(root, "css", "app.css")
	writeCSSFile(t, entry, readCSSFile(t, entry)+`@source "../vendor/`+companionModulePath+`";`+"\n")

	if vendored {
		writeCSSFile(t, filepath.Join(root, "vendor", companionModulePath, "appshell.go"), "package appshell\n")
	}

	return root
}

func TestCSSSyncWritesStampedLibraryFiles(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	root := newCSSConsumer(t, libraryVersion())

	if err := cssSync(root, defaultCSSOptions(), &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	for _, file := range libraryFiles {
		content := readCSSFile(t, filepath.Join(root, "css", file.name))

		canonical, err := libraryContent(file.name)
		if err != nil {
			t.Fatalf("libraryContent(%s): %v", file.name, err)
		}

		version, body := splitStamp([]byte(content))
		if version != libraryVersion() {
			t.Errorf("%s stamped %q, want %q", file.name, version, libraryVersion())
		}

		if !bytes.Equal(body, canonical) {
			t.Errorf("%s body differs from the embedded canonical file", file.name)
		}
	}

	for _, want := range []string{
		`@source "./templ-components-classes.txt";`, `@import "./templ-components.css";`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("sync output lacks the wiring line %s; got:\n%s", want, out.String())
		}
	}
}

func TestCSSCheckPassesOnSyncedWiredConsumer(t *testing.T) {
	t.Parallel()

	root, opts := syncedWiredConsumer(t)

	var out bytes.Buffer

	if failures := cssCheck(root, opts, &out); failures != 0 {
		t.Fatalf("cssCheck reported %d failure(s) on a synced, wired consumer:\n%s", failures, out.String())
	}

	var syncOut bytes.Buffer

	if err := cssSync(root, opts, &syncOut); err != nil {
		t.Fatalf("second cssSync: %v", err)
	}

	if strings.Contains(syncOut.String(), "wrote") || strings.Contains(syncOut.String(), "refreshed") {
		t.Errorf("second sync rewrote up-to-date files:\n%s", syncOut.String())
	}

	if !strings.Contains(syncOut.String(), "already reaches every library file") {
		t.Errorf("second sync should confirm the wiring instead of hinting:\n%s", syncOut.String())
	}
}

func TestCSSCheckFailsWhileEntryIsNotWired(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	root := newCSSConsumer(t, libraryVersion())

	if err := cssSync(root, defaultCSSOptions(), &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	if failures := cssCheck(root, defaultCSSOptions(), &out); failures != 2 {
		t.Errorf("failures = %d, want 2 (classes not reached, stylesheet not imported):\n%s", failures, out.String())
	}

	for _, want := range []string{
		"a Tailwind entry reaches the library's classes",
		"a Tailwind entry imports the library stylesheet",
		`@source "./templ-components-classes.txt"; (after ` + "`tc css sync`" + `)`,
		"when `go mod vendor` runs before Tailwind",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestCSSCheckFailsOnDriftAndMissingFiles(t *testing.T) {
	t.Parallel()

	root, opts := syncedWiredConsumer(t)
	custom := filepath.Join(root, "css", customName)
	corpus := filepath.Join(root, "css", corpusName)

	writeCSSFile(t, custom, readCSSFile(t, custom)+"\n.my-rule {}\n")

	var out bytes.Buffer

	// The entry still imports the synced stylesheet, so only the drifted file counts.
	failures := cssCheck(root, opts, &out)
	if failures != 1 || !strings.Contains(out.String(), "differs from "+libraryVersion()) {
		t.Errorf("drifted custom.css not reported (failures = %d):\n%s", failures, out.String())
	}

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync repairs a stamped copy without --force: %v", err)
	}

	if err := os.Remove(corpus); err != nil {
		t.Fatalf("remove corpus: %v", err)
	}

	out.Reset()

	failures = cssCheck(root, opts, &out)
	if failures != 2 || !strings.Contains(out.String(), "templ-components-classes.txt ("+corpus+") present") ||
		!strings.Contains(out.String(), "a Tailwind entry reaches the library's classes") {
		t.Errorf("missing corpus not reported (failures = %d):\n%s", failures, out.String())
	}

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync restores the corpus: %v", err)
	}

	out.Reset()

	if failures = cssCheck(root, opts, &out); failures != 0 {
		t.Errorf("check after repair reported %d failure(s):\n%s", failures, out.String())
	}
}

func TestCSSCheckReportsUnstampedDivergentCopy(t *testing.T) {
	t.Parallel()

	root, opts := syncedWiredConsumer(t)
	custom := filepath.Join(root, "css", customName)

	writeCSSFile(t, custom, "/* an older scaffold */\n.mine {}\n")

	var out bytes.Buffer

	failures := cssCheck(root, opts, &out)
	if failures != 1 || !strings.Contains(out.String(), "carries no tc css stamp") ||
		!strings.Contains(out.String(), "tc css sync --force") {
		t.Errorf("unstamped divergent copy not reported with the --force hint (failures = %d):\n%s", failures,
			out.String())
	}
}

func TestCSSSyncRefusesVersionMismatch(t *testing.T) {
	t.Parallel()

	root := newCSSConsumer(t, "v0.0.1")

	err := cssSync(root, defaultCSSOptions(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "go.mod pins v0.0.1 but this tc is "+libraryVersion()) ||
		!strings.Contains(err.Error(), syncCommand) {
		t.Fatalf("mismatched pin should refuse with the pinned-version command, got: %v", err)
	}

	for _, file := range libraryFiles {
		if _, statErr := os.Stat(filepath.Join(root, "css", file.name)); statErr == nil {
			t.Errorf("%s was written although the pin does not match this tc", file.name)
		}
	}
}

func TestCSSSyncRefusesUnstampedDivergentCopy(t *testing.T) {
	t.Parallel()

	root := newCSSConsumer(t, libraryVersion())
	custom := filepath.Join(root, "css", customName)

	writeCSSFile(t, custom, "/* mine */\n.mine {}\n")

	err := cssSync(root, defaultCSSOptions(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("unstamped divergent copy should be refused, got: %v", err)
	}

	for _, file := range libraryFiles {
		if file.name == customName {
			continue
		}

		if _, statErr := os.Stat(filepath.Join(root, "css", file.name)); statErr == nil {
			t.Errorf("%s was written although the run was refused (sync must be all or nothing)", file.name)
		}
	}

	opts := defaultCSSOptions()
	opts.force = true

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("--force cssSync: %v", err)
	}

	if !strings.HasPrefix(readCSSFile(t, custom), "/* "+stampMarker+libraryVersion()) {
		t.Errorf("--force did not replace the copy with the stamped canonical file")
	}

	opts = defaultCSSOptions()
	opts.scaffold = true

	writeCSSFile(t, custom, "/* mine again */\n.mine {}\n")

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("scaffold cssSync: %v", err)
	}

	if readCSSFile(t, custom) != "/* mine again */\n.mine {}\n" {
		t.Errorf("scaffold mode must never replace an existing file")
	}
}

func TestCSSSyncScaffoldsWithoutGoMod(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	opts := defaultCSSOptions()
	opts.dir = filepath.Join(root, "styles")
	opts.scaffold = true

	var out bytes.Buffer

	if err := cssSync(root, opts, &out); err != nil {
		t.Fatalf("scaffold cssSync: %v", err)
	}

	if !strings.Contains(out.String(), "scaffolding anyway") {
		t.Errorf("scaffold mode should warn about the missing pin:\n%s", out.String())
	}

	for _, file := range libraryFiles {
		if _, err := os.Stat(filepath.Join(opts.dir, file.name)); err != nil {
			t.Errorf("%s missing after scaffold: %v", file.name, err)
		}
	}

	if err := cssSync(root, defaultCSSOptions(), &bytes.Buffer{}); err == nil {
		t.Errorf("a project without go.mod must not sync outside scaffold mode")
	}
}

func TestCSSDirectoryDerivesFromReferencedPaths(t *testing.T) {
	t.Parallel()

	root := newCSSConsumer(t, libraryVersion())
	writeCSSFile(
		t,
		filepath.Join(root, "css", "app.css"),
		"@import \"tailwindcss\" source(none);\n@import \"./base.css\";\n",
	)
	writeCSSFile(t, filepath.Join(root, "css", "base.css"),
		"@source \"../lib/tc/templ-components-classes.txt\";\n@import \"../lib/tc/custom.css\";\n"+
			"@import \"../lib/tc/templ-components-theme.css\";\n@import \"../lib/tc/safelist.css\";\n")

	if err := cssSync(root, defaultCSSOptions(), &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	for _, file := range libraryFiles {
		if _, err := os.Stat(filepath.Join(root, "lib", "tc", file.name)); err != nil {
			t.Errorf("%s should be synced next to the paths the entry references: %v", file.name, err)
		}

		if _, err := os.Stat(filepath.Join(root, "css", file.name)); err == nil {
			t.Errorf("%s was synced beside the entry although the wiring points elsewhere", file.name)
		}
	}

	var out bytes.Buffer

	if failures := cssCheck(root, defaultCSSOptions(), &out); failures != 0 {
		t.Errorf("cssCheck reported %d failure(s):\n%s", failures, out.String())
	}
}

func TestCSSDiscoveryIgnoresCompiledOutputAndVendor(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeCSSFile(t, filepath.Join(root, "app.css"), consumerEntry)
	writeCSSFile(t, filepath.Join(root, "static", "app.css"), "@layer theme{:root{}}")
	writeCSSFile(t, filepath.Join(root, "vendor", "lib", "index.css"), consumerEntry)
	writeCSSFile(t, filepath.Join(root, "other", "site.css"), "@import 'tailwindcss';\n")
	writeCSSFile(t, filepath.Join(root, "commented", "x.css"), "/* @import \"tailwindcss\"; */\n.mine{}\n")

	entries, err := tailwindEntries(root, defaultCSSOptions())
	if err != nil {
		t.Fatalf("tailwindEntries: %v", err)
	}

	want := []string{filepath.Join(root, "app.css"), filepath.Join(root, "other", "site.css")}
	if len(entries) != len(want) {
		t.Fatalf("entries = %v, want %v", entries, want)
	}

	for i := range want {
		if entries[i] != want[i] {
			t.Errorf("entries[%d] = %s, want %s", i, entries[i], want[i])
		}
	}
}

func TestSplitStamp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		version string
		body    string
	}{
		{
			name:    "css stamp",
			content: "/* tc:sync templ-components v1.2.3 (x) */\n.a{}\n",
			version: "v1.2.3",
			body:    ".a{}\n",
		},
		{name: "text stamp", content: "# tc:sync templ-components v1.2.3 (x)\na\n", version: "v1.2.3", body: "a\n"},
		{
			name: "companion stamp", content: "# tc:sync github.com/larsartmann/go-appkit/appshell v0.1.1 (x)\na\n",
			version: "v0.1.1", body: "a\n",
		},
		{
			name: "stamp of a module that is no companion", content: "# tc:sync example.com/other v0.1.1 (x)\na\n",
			version: "", body: "# tc:sync example.com/other v0.1.1 (x)\na\n",
		},
		{name: "unstamped", content: ".a{}\n", version: "", body: ".a{}\n"},
		{
			name: "stamp not on first line", content: ".a{}\n/* tc:sync templ-components v1.2.3 */\n", version: "",
			body: ".a{}\n/* tc:sync templ-components v1.2.3 */\n",
		},
		{
			name: "stamp not at line start", content: ".a{} /* tc:sync templ-components v1.2.3 */\n", version: "",
			body: ".a{} /* tc:sync templ-components v1.2.3 */\n",
		},
		{name: "empty", content: "", version: "", body: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			version, body := splitStamp([]byte(test.content))
			if version != test.version || string(body) != test.body {
				t.Errorf("splitStamp() = (%q, %q), want (%q, %q)", version, body, test.version, test.body)
			}
		})
	}
}

func TestCSSDirectives(t *testing.T) {
	t.Parallel()

	text := `@import "tailwindcss" source(none);
@import "tailwindcss/theme.css";
/* @import "./commented.css"; */
@source not "../docs";
@source "./templ-components-classes.txt";
@source inline("[p-4]");
@source "../views/**/*.templ";
@import "../lib/custom.css" layer(components);
@import url("https://example.com/x.css");
@import 'single quoted.css';
@import "../noext";
.mine { content: "@import fake.css"; }
`
	directives := cssDirectives(text)

	want := []string{
		"source ./templ-components-classes.txt",
		"source ../views/**/*.templ",
		"import ../lib/custom.css",
		"import single quoted.css",
		"import ../noext",
	}

	if len(directives) != len(want) {
		t.Fatalf("cssDirectives() returned %d directive(s), want %d: %+v", len(directives), len(want), directives)
	}

	for i, expected := range want {
		kind := "source"
		if directives[i].isImport {
			kind = "import"
		}

		if got := kind + " " + directives[i].target; got != expected {
			t.Errorf("directive[%d] = %q, want %q", i, got, expected)
		}
	}
}

func TestRequireVersionFindsModuleInBothForms(t *testing.T) {
	t.Parallel()

	content := "module x\n\nrequire github.com/a-h/templ v0.3.1118\n\nrequire (\n\t" + libraryModulePath +
		" v1.27.2 // indirect\n\t" + libraryModulePath + "/utils v1.27.2\n)\n\nreplace " + libraryModulePath +
		" => ../templ-components\n"

	tests := []struct {
		module string
		want   string
		found  bool
	}{
		{module: libraryModulePath, want: "v1.27.2", found: true},
		{module: libraryModulePath + "/utils", want: "v1.27.2", found: true},
		{module: "github.com/a-h/templ", want: "v0.3.1118", found: true},
		{module: "example.com/absent", want: "", found: false},
	}

	for _, test := range tests {
		version, found := requireVersion(content, test.module)
		if version != test.want || found != test.found {
			t.Errorf("requireVersion(%q) = (%q, %v), want (%q, %v)", test.module, version, found, test.want, test.found)
		}
	}
}

func TestFindGoModWalksUpward(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeCSSFile(t, filepath.Join(root, "go.mod"), "module x\n")

	found, ok := findGoMod(filepath.Join(root, "a", "b"))
	if !ok || found != filepath.Join(root, "go.mod") {
		t.Errorf("findGoMod() = (%q, %v), want (%q, true)", found, ok, filepath.Join(root, "go.mod"))
	}

	if _, ok := findGoMod(t.TempDir()); ok {
		t.Errorf("findGoMod() found a go.mod above a directory that has none")
	}
}

func TestParseCSSArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		args    []string
		mode    string
		opts    cssOptions
		wantErr bool
	}{
		{args: []string{"sync"}, mode: "sync", opts: defaultCSSOptions()},
		{
			args: []string{"sync", "--force", "--dir", "styles"}, mode: "sync",
			opts: cssOptions{dir: "styles", force: true, css: "", scaffold: false},
		},
		{
			args: []string{"check", "--css", "css/app.css"}, mode: "check",
			opts: cssOptions{dir: "", force: false, css: "css/app.css", scaffold: false},
		},
		{args: nil, wantErr: true},
		{args: []string{"build"}, wantErr: true},
		{args: []string{"sync", "--dir"}, wantErr: true},
		{
			args: []string{"check", "--force"}, mode: "check",
			opts: cssOptions{dir: "", force: true, css: "", scaffold: false},
		},
	}

	for _, test := range tests {
		mode, opts, err := parseCSSArgs(test.args)
		if (err != nil) != test.wantErr || mode != test.mode || opts != test.opts {
			t.Errorf("parseCSSArgs(%v) = (%q, %+v, %v), want (%q, %+v, err=%v)", test.args, mode, opts, err,
				test.mode, test.opts, test.wantErr)
		}
	}
}

// TestStarterFilesMatchTemplates keeps the embedded starter identical to
// templates/: the starter is excluded from the mirror guard ("curated, no
// twins"), which let its theme copy drift once. `tc css sync` writes these
// bytes, so drift here ships stale CSS to every consumer.
func TestStarterFilesMatchTemplates(t *testing.T) {
	t.Parallel()

	names := make([]string, 0, len(libraryFiles)+1)
	names = append(names, starterEntryName)

	for _, file := range libraryFiles {
		names = append(names, file.name)
	}

	for _, name := range names {
		starter, err := sourcesFS.ReadFile(filepath.Join("_sources", "starter", name))
		if err != nil {
			t.Errorf("starter does not embed %s: %v", name, err)

			continue
		}

		template, err := os.ReadFile(filepath.Join("..", "..", "templates", name))
		if err != nil {
			t.Errorf("templates/%s unreadable: %v", name, err)

			continue
		}

		if !bytes.Equal(starter, template) {
			t.Errorf("cmd/tc/_sources/starter/%s differs from templates/%s; re-copy it (tc css sync ships these bytes)",
				name, name)
		}
	}

	corpus, err := libraryContent(corpusName)
	if err != nil || !strings.Contains(string(corpus), "package display") {
		t.Errorf("the embedded class corpus should carry the library sources, got (%v, %d bytes)", err, len(corpus))
	}
}

func TestInventoryCompanion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		file   string
		module string
	}{
		{name: "companion inventory", file: companionInventoryName, module: companionModulePath},
		{name: "library corpus", file: corpusName, module: ""},
		{name: "inventory of a module that is no companion", file: "other-classes.txt", module: ""},
		{name: "no file", file: "", module: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if module := inventoryCompanion(test.file); module != test.module {
				t.Errorf("inventoryCompanion(%q) = %q, want %q", test.file, module, test.module)
			}
		})
	}
}

func TestVendoredCompanion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		path   string
		module string
	}{
		{name: "vendor directory", path: "/srv/vendor/" + companionModulePath, module: companionModulePath},
		{
			name:   "vendor directory by a relative path",
			path:   "vendor/" + companionModulePath,
			module: companionModulePath,
		},
		{name: "directory above it", path: "/srv/vendor/github.com/larsartmann/go-appkit", module: companionModulePath},
		{name: "the whole vendor tree", path: "/srv/vendor", module: companionModulePath},
		{name: "single file inside it", path: "/srv/vendor/" + companionModulePath + "/navlist.templ", module: ""},
		{name: "sibling with a longer name", path: "/srv/vendor/" + companionModulePath + "-extra", module: ""},
		{name: "library vendor directory", path: "/srv/vendor/" + libraryModulePath, module: ""},
		{name: "outside a vendor tree", path: "/srv/" + companionModulePath, module: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if module := vendoredCompanion(test.path); module != test.module {
				t.Errorf("vendoredCompanion(%q) = %q, want %q", test.path, module, test.module)
			}
		})
	}
}

// TestCSSSyncWritesCompanionInventory covers the sync in a module that
// requires the companion: the inventory is copied beside the entry from the
// module go.mod pins, under a stamp naming that module and version, and the
// entry is told the line that scans it.
func TestCSSSyncWritesCompanionInventory(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")

	root := newCompanionConsumer(t)

	var out bytes.Buffer

	if err := cssSync(root, defaultCSSOptions(), &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	target := filepath.Join(root, "css", companionInventoryName)

	content := readCSSFile(t, target)

	version, body := splitStamp([]byte(content))
	if version != companionVersion || string(body) != companionInventoryContent {
		t.Errorf("the copy should carry %s over the module's inventory, got stamp %q over %d body bytes:\n%s",
			companionVersion, version, len(body), content)
	}

	stamp := "# tc:sync " + companionModulePath + " " + companionVersion +
		" (companion-owned, do not edit; regenerate with: " + syncCommand + ")"
	if first, _, _ := strings.Cut(content, "\n"); first != stamp {
		t.Errorf("stamp line = %q, want %q", first, stamp)
	}

	for _, want := range []string{
		"tc: wrote " + target,
		"tc css: " + filepath.Join(root, "css", "app.css") + " does not scan the classes of " + companionModulePath +
			" yet; add these lines to it:",
		"  " + companionWiringLine,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("sync output lacks %q; got:\n%s", want, out.String())
		}
	}
}

// TestCSSCheckReportsCompanionInventory covers the consumer that synced with
// a tc that did not carry the companion: the library is wired, the companion
// is neither copied nor scanned, which is what leaves a shell unstyled.
func TestCSSCheckReportsCompanionInventory(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")

	root := newCompanionConsumer(t)
	opts := defaultCSSOptions()

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	entry := filepath.Join(root, "css", "app.css")
	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry), "@source ", wiringBlock+"@source ", 1))

	target := filepath.Join(root, "css", companionInventoryName)
	if err := os.Remove(target); err != nil {
		t.Fatalf("remove the companion copy: %v", err)
	}

	var out bytes.Buffer

	failures := cssCheck(root, opts, &out)
	if failures != 2 || strings.Count(out.String(), "[FAIL]") != 2 {
		t.Errorf("an unwired companion should fail exactly twice (failures = %d):\n%s", failures, out.String())
	}

	for _, want := range []string{
		"[FAIL] " + companionInventoryName + " (" + target + ") present",
		"[FAIL] a Tailwind entry scans " + companionInventoryName + " (" + companionModulePath + ")",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check output lacks %q:\n%s", want, out.String())
		}
	}

	out.Reset()

	if err := cssSync(root, opts, &out); err != nil {
		t.Fatalf("second cssSync: %v", err)
	}

	if !strings.Contains(out.String(), "tc: wrote "+target) {
		t.Errorf("the second sync should restore the companion copy:\n%s", out.String())
	}

	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry), "@source ", companionWiringLine+"\n@source ", 1))

	out.Reset()

	if failures = cssCheck(root, opts, &out); failures != 0 {
		t.Fatalf("check on a copied and scanned companion reported %d failure(s):\n%s", failures, out.String())
	}

	for _, want := range []string{
		"[pass] " + companionInventoryName + " (" + target + ") matches the go.mod pin (" + companionModulePath + " " +
			companionVersion + ")",
		"[pass] a Tailwind entry scans " + companionInventoryName + " (" + companionModulePath + ")",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check output lacks %q:\n%s", want, out.String())
		}
	}
}

// TestCSSSyncRefreshesCompanionInventoryAfterBump covers the copy whose bytes
// did not change between two companion versions: the check compares stamps,
// so the sync after a bump has to refresh the copy, not keep it.
func TestCSSSyncRefreshesCompanionInventoryAfterBump(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")

	root, opts := wiredCompanionConsumer(t)

	goModPath := filepath.Join(root, "go.mod")
	writeCSSFile(t, goModPath, strings.Replace(readCSSFile(t, goModPath),
		companionModulePath+" "+companionVersion, companionModulePath+" v0.1.2", 1))

	target := filepath.Join(root, "css", companionInventoryName)

	var out bytes.Buffer

	if failures := cssCheck(root, opts, &out); failures != 1 || !strings.Contains(out.String(),
		"[FAIL] "+companionInventoryName+" ("+target+") is stamped "+companionVersion+" but go.mod pins "+
			companionModulePath+" v0.1.2") {
		t.Errorf("a copy stamped with the previous version should fail exactly once (failures = %d):\n%s", failures,
			out.String())
	}

	out.Reset()

	if err := cssSync(root, opts, &out); err != nil {
		t.Fatalf("cssSync after the bump: %v", err)
	}

	if want := "tc: refreshed " + target + " (was stamped " + companionVersion + ")"; !strings.Contains(
		out.String(),
		want,
	) {
		t.Errorf("sync after a bump should refresh the copy, want %q; got:\n%s", want, out.String())
	}

	if version, _ := splitStamp([]byte(readCSSFile(t, target))); version != "v0.1.2" {
		t.Errorf("the copy is stamped %q after the bump, want v0.1.2", version)
	}
}

// TestCSSSyncStampsHandCopiedCompanionInventory covers the copy a consumer
// made by hand, as the inventory's own header says to: identical to the
// module's file but unstamped, it only gains the stamp.
func TestCSSSyncStampsHandCopiedCompanionInventory(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")

	root, opts := wiredCompanionConsumer(t)
	target := filepath.Join(root, "css", companionInventoryName)

	writeCSSFile(t, target, companionInventoryContent)

	var out bytes.Buffer

	if err := cssSync(root, opts, &out); err != nil {
		t.Fatalf("cssSync: %v", err)
	}

	if !strings.Contains(out.String(), "tc: stamped "+target) {
		t.Errorf("an identical unstamped copy should be stamped, got:\n%s", out.String())
	}

	content := readCSSFile(t, target)

	version, body := splitStamp([]byte(content))
	if version != companionVersion || string(body) != companionInventoryContent {
		t.Errorf("the stamped copy should carry %s over the module's inventory, got stamp %q over %d body bytes:\n%s",
			companionVersion, version, len(body), content)
	}

	out.Reset()

	if failures := cssCheck(root, opts, &out); failures != 0 {
		t.Errorf("check after stamping the hand copy reported %d failure(s):\n%s", failures, out.String())
	}
}

// TestCSSSyncRefusesEditedCompanionInventory covers a copy the consumer
// edited: it differs from the module's file and carries no stamp, so it may
// hold rules of their own and is only replaced with --force, like a library
// file.
func TestCSSSyncRefusesEditedCompanionInventory(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")

	root, opts := wiredCompanionConsumer(t)
	target := filepath.Join(root, "css", companionInventoryName)

	const edited = "# my own classes\n.extra {}\n"

	writeCSSFile(t, target, edited)

	err := cssSync(root, opts, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(),
		"refusing to overwrite "+target+": it differs from "+companionVersion) {
		t.Fatalf("an edited unstamped copy should be refused, got: %v", err)
	}

	if content := readCSSFile(t, target); content != edited {
		t.Errorf("a refused sync must leave the copy alone; got:\n%s", content)
	}

	opts.force = true

	if err := cssSync(root, opts, &bytes.Buffer{}); err != nil {
		t.Fatalf("--force cssSync: %v", err)
	}

	if !strings.HasPrefix(readCSSFile(t, target), "# tc:sync "+companionModulePath+" "+companionVersion+" ") {
		t.Errorf("--force did not replace the copy with the stamped module file")
	}
}

// TestCSSCheckNamesMissingCompanionVendorDirectory covers the entry that
// names the companion's vendor directory before `go mod vendor` ran: the
// library's tree is there, the companion's is not, and the check says so.
func TestCSSCheckNamesMissingCompanionVendorDirectory(t *testing.T) {
	t.Parallel()

	root := vendoredCompanionConsumer(t, false)

	var out bytes.Buffer

	if failures := cssCheck(root, defaultCSSOptions(), &out); failures != 1 {
		t.Errorf(
			"failures = %d, want 1 (only the companion's vendor directory is missing):\n%s",
			failures,
			out.String(),
		)
	}

	for _, want := range []string{
		"[FAIL] a Tailwind entry scans the vendor directory of " + companionModulePath,
		"fix: the entry names the vendor directory but it does not exist here; run `go mod vendor` before Tailwind",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check output lacks %q:\n%s", want, out.String())
		}
	}
}

// TestCSSCheckPassesOnVendoredCompanionLayout covers the vendored layout of a
// consumer that requires the companion: one entry scans both vendor trees,
// and no synced file is read, so none is checked.
func TestCSSCheckPassesOnVendoredCompanionLayout(t *testing.T) {
	t.Parallel()

	root := vendoredCompanionConsumer(t, true)

	var out bytes.Buffer

	if failures := cssCheck(root, defaultCSSOptions(), &out); failures != 0 {
		t.Fatalf("cssCheck reported %d failure(s) on a vendored companion layout:\n%s", failures, out.String())
	}

	if !strings.Contains(out.String(), "[pass] a Tailwind entry scans the vendor directory of "+companionModulePath) {
		t.Errorf("check output should pass the companion's vendor directory:\n%s", out.String())
	}

	if strings.Contains(out.String(), companionInventoryName+" (") {
		t.Errorf("a vendored layout reads no synced file, so none should be checked:\n%s", out.String())
	}
}

// TestCSSCheckFailsWhenAnotherModulesVendorDirectoryIsScanned pins the entry
// whose only line into the vendor tree names another module: a directory
// under a vendor tree whose modules.txt lists the library is not the
// library's own directory, so the check must report the library's classes as
// unreached instead of passing the scan on it.
func TestCSSCheckFailsWhenAnotherModulesVendorDirectoryIsScanned(t *testing.T) {
	t.Parallel()

	root := vendoredConsumer(t, libraryVersion())
	entry := filepath.Join(root, "css", "app.css")

	writeCSSFile(t, filepath.Join(root, "vendor", templModulePath, "version.go"), "package templ\n")
	writeCSSFile(t, entry, strings.Replace(readCSSFile(t, entry),
		`@source "../vendor/`+libraryModulePath+`";`, `@source "../vendor/`+templModulePath+`";`, 1))

	var out bytes.Buffer

	failures := cssCheck(root, defaultCSSOptions(), &out)

	if failures == 0 {
		t.Errorf("an entry that scans only vendor/%s must fail the check", templModulePath)
	}

	if strings.Contains(out.String(), "[pass] a Tailwind entry scans the library sources") {
		t.Errorf("vendor/%s is not the library's directory, so the library scan must not pass on it", templModulePath)
	}

	if !strings.Contains(out.String(), "[FAIL] a Tailwind entry reaches the library's classes") {
		t.Errorf("the library's classes must be reported as unreached")
	}

	want := `fix: @source "../vendor/` + libraryModulePath + `"; (when ` + "`go mod vendor`" + ` runs before Tailwind)`
	if !strings.Contains(out.String(), want) {
		t.Errorf("check output lacks the vendored fix hint %q", want)
	}

	if strings.Contains(out.String(), "[pass] vendor tree matches the go.mod pin") {
		t.Errorf("a vendor tree the entry does not scan must not pass the version check")
	}

	t.Logf("check output:\n%s", out.String())
}

// TestCSSCheckPassesOnVendorTreeScans covers the entries that scan more than
// the library's own directory: the whole vendor tree, or the namespace
// directory above the library. Both hold the library, and for a consumer that
// requires the companion its vendor directory too, so one line passes both.
func TestCSSCheckPassesOnVendorTreeScans(t *testing.T) {
	t.Parallel()

	namespace := filepath.Join("vendor", "github.com", "larsartmann")

	tests := []struct {
		name      string
		source    string
		scans     string
		companion bool
	}{
		{name: "whole vendor tree", source: `@source "../vendor";`, scans: "vendor"},
		{
			name:   "namespace directory above the library",
			source: `@source "../vendor/github.com/larsartmann";`,
			scans:  namespace,
		},
		{
			name:      "whole vendor tree, companion consumer",
			source:    `@source "../vendor";`,
			scans:     "vendor",
			companion: true,
		},
		{
			name:   "namespace directory above both, companion consumer",
			source: `@source "../vendor/github.com/larsartmann";`, scans: namespace, companion: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root := vendoredConsumer(t, libraryVersion())

			if test.companion {
				requireCompanion(t, root)
				writeCSSFile(t, filepath.Join(root, "vendor", companionModulePath, "appshell.go"), "package appshell\n")
			}

			writeCSSFile(t, filepath.Join(root, "css", "app.css"), "@import \"tailwindcss\" source(none);\n"+
				test.source+"\n"+
				"@import \"../vendor/"+libraryModulePath+"/"+vendoredStylesheetPath+"\";\n")

			var out bytes.Buffer

			if failures := cssCheck(root, defaultCSSOptions(), &out); failures != 0 {
				t.Fatalf("cssCheck reported %d failure(s) on %s:\n%s", failures, test.source, out.String())
			}

			want := []string{
				"[pass] vendor tree matches the go.mod pin (" + libraryVersion() + ")",
				"[pass] a Tailwind entry scans the library sources (" + filepath.Join(root, test.scans) + ")",
				"[pass] a Tailwind entry imports the library stylesheet",
			}

			if test.companion {
				want = append(want, "[pass] a Tailwind entry scans the vendor directory of "+companionModulePath)
			} else if strings.Contains(out.String(), companionModulePath) {
				t.Errorf("a consumer that requires no companion must hear nothing of one:\n%s", out.String())
			}

			for _, line := range want {
				if !strings.Contains(out.String(), line) {
					t.Errorf("check output lacks %q:\n%s", line, out.String())
				}
			}
		})
	}
}

// TestIsModuleDirectory pins what counts as the library's tree: a checkout
// (its go.mod names a library module) and, in a vendor tree, the directory of
// a library module modules.txt lists or one above it — never another module's.
func TestIsModuleDirectory(t *testing.T) {
	t.Parallel()

	root := newCSSConsumer(t, libraryVersion())
	vendor := filepath.Join(root, "vendor")

	// A consumer that imports only the utils sub-module: its tree lists that
	// sub-module and templ, not the library's root module.
	writeCSSFile(t, filepath.Join(vendor, "modules.txt"), "# "+templModulePath+" v0.3.1118\n\n## explicit; go 1.27\n"+
		templModulePath+"\n\n# "+libraryModulePath+"/utils "+libraryVersion()+"\n\n## explicit; go 1.27\n"+
		libraryModulePath+"/utils\n")
	writeCSSFile(t, filepath.Join(vendor, templModulePath, "runtime", "runtime.go"), "package runtime\n")
	writeCSSFile(t, filepath.Join(vendor, libraryModulePath, "utils", "version.go"), "package utils\n")
	writeCSSFile(t, filepath.Join(vendor, libraryModulePath, "icons", "version.go"), "package icons\n")
	writeCSSFile(t, filepath.Join(vendor, libraryModulePath+"-extra", "version.go"), "package extra\n")
	writeCSSFile(t, filepath.Join(root, "layout", "base.templ"), "package layout\n")

	checkout := filepath.Join(root, "checkout")
	writeCSSFile(t, filepath.Join(checkout, "go.mod"), "module "+libraryModulePath+"\n\ngo 1.27\n")

	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "the directory above a listed sub-module", path: filepath.Join(vendor, libraryModulePath), want: true},
		{
			name: "a library sub-module the tree lists",
			path: filepath.Join(vendor, libraryModulePath, "utils"),
			want: true,
		},
		{
			name: "a library sub-module the tree does not list",
			path: filepath.Join(vendor, libraryModulePath, "icons"),
			want: false,
		},
		{
			name: "the namespace directory above the module",
			path: filepath.Join(vendor, "github.com", "larsartmann"),
			want: true,
		},
		{name: "the vendor root", path: vendor, want: true},
		{name: "another module's directory", path: filepath.Join(vendor, templModulePath), want: false},
		{
			name: "a directory below another module's",
			path: filepath.Join(vendor, templModulePath, "runtime"),
			want: false,
		},
		{name: "a sibling with a longer name", path: filepath.Join(vendor, libraryModulePath+"-extra"), want: false},
		{name: "a directory outside any vendor tree", path: filepath.Join(root, "layout"), want: false},
		{name: "a checkout", path: checkout, want: true},
		{name: "a file", path: filepath.Join(vendor, "modules.txt"), want: false},
		{name: "a missing directory", path: filepath.Join(vendor, "github.com", "example", "missing"), want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := isModuleDirectory(test.path, isLibraryModule); got != test.want {
				t.Errorf("isModuleDirectory(%s) = %t, want %t", test.path, got, test.want)
			}
		})
	}
}

// TestCSSCheckFailsWhenAVendorTreeScanReachesNoModule pins the whole-tree
// scan of a tree that holds neither module: modules.txt still lists the
// library and the companion while their directories are gone, or the vendor
// directory itself is. Neither scan may pass on that, both must name
// `go mod vendor`, and nothing may advise a sync.
func TestCSSCheckFailsWhenAVendorTreeScanReachesNoModule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remove func(t *testing.T, root string)
	}{
		{
			name: "module directories missing, modules.txt still lists them",
			remove: func(t *testing.T, root string) {
				t.Helper()

				if err := os.Remove(filepath.Join(root, "vendor", libraryModulePath)); err != nil {
					t.Fatalf("remove the vendored library: %v", err)
				}
			},
		},
		{
			name: "vendor directory missing",
			remove: func(t *testing.T, root string) {
				t.Helper()

				if err := os.RemoveAll(filepath.Join(root, "vendor")); err != nil {
					t.Fatalf("remove the vendor tree: %v", err)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			root := vendoredConsumer(t, libraryVersion())
			requireCompanion(t, root)

			modulesTxt := filepath.Join(root, "vendor", "modules.txt")
			writeCSSFile(t, modulesTxt, readCSSFile(t, modulesTxt)+
				"\n# "+companionModulePath+" "+companionVersion+"\n\n## explicit; go 1.27\n"+companionModulePath+"\n")

			test.remove(t, root)

			writeCSSFile(t, filepath.Join(root, "css", "app.css"), "@import \"tailwindcss\" source(none);\n"+
				"@source \"../vendor\";\n"+
				"@import \"../vendor/"+libraryModulePath+"/"+vendoredStylesheetPath+"\";\n")

			var out bytes.Buffer

			cssCheck(root, defaultCSSOptions(), &out)

			assertVendorTreeScanReachesNoModule(t, out.String())
		})
	}
}

// assertVendorTreeScanReachesNoModule fails the test unless the check output
// of an entry that scans the whole vendor tree passes no scan of a tree that
// holds neither module, fails both with their own go mod vendor hint, and
// advises no sync.
func assertVendorTreeScanReachesNoModule(t *testing.T, out string) {
	t.Helper()

	for _, pass := range []string{
		"[pass] a Tailwind entry scans the library sources",
		"[pass] a Tailwind entry scans the vendor directory of " + companionModulePath,
		"[pass] vendor tree matches the go.mod pin",
	} {
		if strings.Contains(out, pass) {
			t.Errorf("a tree that holds neither module must not print %q", pass)
		}
	}

	for _, fail := range []string{
		"[FAIL] a Tailwind entry scans the library's vendor tree",
		"[FAIL] a Tailwind entry scans the vendor directory of " + companionModulePath,
	} {
		if !strings.Contains(out, fail) {
			t.Errorf("check output lacks %q", fail)
		}
	}

	for _, hint := range []string{
		"the entry names the vendor tree but it does not exist here; run `go mod vendor` before Tailwind",
		"the entry names the vendor directory but it does not exist here; run `go mod vendor` before Tailwind",
	} {
		if count := strings.Count(out, hint); count != 1 {
			t.Errorf("each scan should carry its go mod vendor hint once; %q appears %d time(s)", hint, count)
		}
	}

	if strings.Contains(out, "fix: run `tc css sync`") {
		t.Errorf("an entry that scans the vendor tree must not be advised to sync")
	}

	t.Logf("check output:\n%s", out)
}
