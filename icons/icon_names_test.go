package icons

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestIconNames(t *testing.T) {
	t.Parallel()

	for _, name := range allIconNames() {
		t.Run(string(name), func(t *testing.T) {
			t.Parallel()

			if name == "" {
				t.Errorf("icon name should not be empty")
			}
		})
	}
}

func TestIconCount(t *testing.T) {
	t.Parallel()
	// allIconNames includes Spinner which is handled specially (not in iconPathData)
	if len(allIconNames()) != len(iconPathData)+1 {
		t.Errorf(
			"allIconNames has %d entries, iconPathData has %d (+1 Spinner) — they must stay in sync",
			len(allIconNames()),
			len(iconPathData),
		)
	}
}

func TestAllIconNamesExportedIsSorted(t *testing.T) {
	t.Parallel()

	names := AllIconNames()
	if len(names) != len(allIconNames()) {
		t.Fatalf("AllIconNames has %d entries, allIconNames has %d", len(names), len(allIconNames()))
	}

	if !slices.IsSorted(names) {
		t.Error("AllIconNames is not sorted alphabetically")
	}
}

func TestAllIconNamesCoversIconPathData(t *testing.T) {
	t.Parallel()

	nameSet := make(map[Name]bool, len(allIconNames()))
	for _, n := range allIconNames() {
		nameSet[n] = true
	}

	for name := range iconPathData {
		if !nameSet[name] {
			t.Errorf("iconPathData has %q but allIconNames does not", name)
		}
	}
}

func TestIconPathsNoEmptySegments(t *testing.T) {
	t.Parallel()

	for name, data := range iconPathData {
		parts := strings.SplitSeq(data, "|")
		for p := range parts {
			if p == "" {
				t.Errorf("icon %q has empty path segment in iconPathData", name)
			}
		}
	}
}

func TestIconPathDataNoPipeInSVGPaths(t *testing.T) {
	t.Parallel()

	for name, data := range iconPathData {
		if strings.HasPrefix(data, "|") || strings.HasSuffix(data, "|") {
			t.Errorf("icon %q has leading/trailing | separator: %q", name, data)
		}

		if strings.Contains(data, "||") {
			t.Errorf("icon %q has double | separator: %q", name, data)
		}
	}
}

func TestIconPathJSProducesValidHTML(t *testing.T) {
	t.Parallel()

	for name := range iconPathData {
		result := IconPathJS(name)
		if !strings.HasPrefix(result, `<path`) {
			t.Errorf("IconPathJS(%q) should start with <path, got: %s", name, result[:50])
		}

		if !strings.HasSuffix(result, `"/>`) {
			t.Errorf("IconPathJS(%q) should end with \"/>, got: %s", name, result[len(result)-20:])
		}
	}
}

func TestIconPathsFallbackOnUnknown(t *testing.T) {
	t.Parallel()

	paths := iconPaths(Name("nonexistent"))

	questionPaths := iconPaths(Question)
	if len(paths) != len(questionPaths) {
		t.Errorf("unknown icon should fall back to Question, got %d paths, want %d", len(paths), len(questionPaths))
	}
}

func TestSpinnerIsSpecialAndFallsBackToQuestion(t *testing.T) {
	t.Parallel()

	if !specialIcons[Spinner] {
		t.Fatal("Spinner must be in specialIcons so it doesn't silently return wrong path data")
	}

	spinnerPaths := IconPathData(Spinner)

	questionPaths := IconPathData(Question)
	if len(spinnerPaths) != len(questionPaths) {
		t.Errorf(
			"IconPathData(Spinner) should fall back to Question, got %d paths, want %d",
			len(spinnerPaths),
			len(questionPaths),
		)
	}

	for i, p := range spinnerPaths {
		if p != questionPaths[i] {
			t.Errorf("IconPathData(Spinner)[%d] = %q, want Question fallback %q", i, p, questionPaths[i])
		}
	}
}

func TestAllExportedNameConstsHavePathDataOrAreSpecial(t *testing.T) {
	t.Parallel()
	// Every exported Name const must either be in iconPathData, be an alias
	// of a name in iconPathData, or be a special icon (Spinner). A const added
	// without a map entry would silently render as Question — this test catches
	// that regression.
	allNames := allIconNames()
	for _, name := range allNames {
		if specialIcons[name] {
			continue
		}

		if _, ok := iconPathData[name]; ok {
			continue
		}

		if alias, ok := iconAliases[name]; ok {
			if _, ok := iconPathData[alias]; ok {
				continue
			}
		}

		t.Errorf(
			"Name const %q has no iconPathData entry and is not special — would silently fall back to Question",
			name,
		)
	}
}

func TestNameIsValidAcceptsAliases(t *testing.T) {
	t.Parallel()

	for alias, canonical := range iconAliases {
		if !NameIsValid(alias) {
			t.Errorf("NameIsValid(%q) = false, want true (alias of %q)", alias, canonical)
		}

		if !NameIsValid(canonical) {
			t.Errorf("NameIsValid(%q) = false, want true (canonical name)", canonical)
		}
	}

	if !NameIsValid(Spinner) {
		t.Error("NameIsValid(Spinner) = false, want true")
	}

	for _, invalid := range []Name{"", "not-an-icon", "question-mark"} {
		if NameIsValid(invalid) {
			t.Errorf("NameIsValid(%q) = true, want false", invalid)
		}
	}
}

// exportedNameConstValues parses icon_names.go and returns the string value of
// every exported const of type Name, so a test can walk the constants as they
// are declared rather than as any runtime map happens to list them. Every
// const in that file carries its own type and a string literal value; a spec
// written any other way fails the test instead of slipping past it.
func exportedNameConstValues(t *testing.T) []Name {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "icon_names.go", nil, 0)
	if err != nil {
		t.Fatalf("parse icon_names.go: %v", err)
	}

	values := make([]Name, 0, len(allIconNames()))

	for _, spec := range nameConstSpecs(file) {
		for i, name := range spec.Names {
			if !token.IsExported(name.Name) || i >= len(spec.Values) {
				continue
			}

			values = append(values, nameConstStringValue(t, name.Name, spec.Values[i]))
		}
	}

	return values
}

// nameConstSpecs returns every const spec of the file that is declared with
// type Name.
func nameConstSpecs(file *ast.File) []*ast.ValueSpec {
	var specs []*ast.ValueSpec

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}

		for _, spec := range gen.Specs {
			if valueSpec, isValue := spec.(*ast.ValueSpec); isValue && isNameTyped(valueSpec.Type) {
				specs = append(specs, valueSpec)
			}
		}
	}

	return specs
}

func isNameTyped(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)

	return ok && ident.Name == "Name"
}

func nameConstStringValue(t *testing.T, name string, expr ast.Expr) Name {
	t.Helper()

	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		t.Fatalf("Name const %s has an unsupported value %s, want a string literal", name, expr)
	}

	value, err := strconv.Unquote(literal.Value)
	if err != nil {
		t.Fatalf("Name const %s: unquote %s: %v", name, literal.Value, err)
	}

	return Name(value)
}

func TestEveryExportedNameConstIsValid(t *testing.T) {
	t.Parallel()

	values := exportedNameConstValues(t)
	if len(values) < len(allIconNames()) {
		t.Fatalf(
			"parsed %d exported Name consts from icon_names.go, fewer than the %d listed icons",
			len(values),
			len(allIconNames()),
		)
	}

	for _, alias := range []Name{HandThumbUp, ArrowPath, Bars3} {
		if !slices.Contains(values, alias) {
			t.Errorf("alias const %q is missing from the parsed Name consts", alias)
		}
	}

	for _, value := range values {
		if !NameIsValid(value) {
			t.Errorf("exported Name const %q is rejected by NameIsValid — it would render as Question", value)
		}
	}
}

func TestAllIconNamesAreValid(t *testing.T) {
	t.Parallel()

	for _, name := range AllIconNames() {
		if !NameIsValid(name) {
			t.Errorf("AllIconNames lists %q but NameIsValid rejects it", name)
		}
	}
}

func TestAliasRendersAsItsCanonicalIcon(t *testing.T) {
	t.Parallel()

	for alias, canonical := range iconAliases {
		if !slices.Equal(IconPathData(alias), IconPathData(canonical)) {
			t.Errorf("IconPathData(%q) differs from its canonical icon %q", alias, canonical)
		}
	}
}
