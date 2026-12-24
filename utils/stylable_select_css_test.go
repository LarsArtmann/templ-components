package utils

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestStylableSelectClosedControlBelongsToItsUtilities pins the cascade
// contract of the `.tc-select` block in templates/custom.css, which
// forms.Select opts into with Stylable: true. The file is unlayered, so
// every declaration in it outranks the component's utility classes. The
// block may spend that rank on the one-row flex layout and the picker
// cluster only: a closed-select rule that re-declares padding, border,
// color or focus stacks a second edge, radius and halo on the shared input
// classes, and the select then differs from the native one a browser
// without `appearance: base-select` renders from the same markup.
func TestStylableSelectClosedControlBelongsToItsUtilities(t *testing.T) {
	t.Parallel()

	rules := stylableSelectRules(t)

	closed, found := stylesheetRuleWithSelector(rules, "select.tc-select")
	if !found {
		t.Fatalf("the base-select block has no %q rule", "select.tc-select")
	}

	for _, declaration := range []string{"display: flex;", "align-items: center;"} {
		if !strings.Contains(stylesheetOwnDeclarations(closed.body), declaration) {
			t.Errorf("the closed select must declare %q: the shared input class carries `block`, "+
				"which wraps ::picker-icon under the text", declaration)
		}
	}

	for _, rule := range rules {
		if !isClosedSelectSelector(rule.selector) {
			continue
		}

		for _, property := range stylesheetProperties(stylesheetOwnDeclarations(rule.body)) {
			if isUtilityOwnedProperty(property) {
				t.Errorf("%s declares %q; the unlayered rule outranks the shared input class that "+
					"already sets it (double edge, second radius, second focus halo)",
					strings.Join(strings.Fields(rule.selector), " "), property)
			}
		}
	}
}

// TestStylableSelectDarkRulesAnchorOnTheSelect pins where the block's dark
// rules may live. `@variant dark` nested inside a ::picker or ::picker-icon
// rule compiles to `::picker(select):where(.dark *)`, a selector that
// matches nothing because a picker pseudo-element is not an element inside
// .dark: until 2026-12-22 every dark rule of the picker cluster was dead
// and the dark picker opened white. The dark option hover must also follow
// the light one, which it ties on specificity and outranks only by order.
func TestStylableSelectDarkRulesAnchorOnTheSelect(t *testing.T) {
	t.Parallel()

	rules := stylableSelectRules(t)

	for _, rule := range rules {
		if strings.Contains(rule.selector, "::") && strings.Contains(rule.body, "@variant dark") {
			t.Errorf("%s nests @variant dark: compiled, the variant attaches to the pseudo-element "+
				"and the rule never matches; anchor it on the select and nest `&::picker(select)`", rule.selector)
		}
	}

	darkIndex, lightHoverIndex := -1, -1

	for index, rule := range rules {
		if rule.selector == "select.tc-select" && strings.Contains(rule.body, "@variant dark") {
			darkIndex = index
		}

		if strings.HasPrefix(rule.selector, "select.tc-select option:hover") {
			lightHoverIndex = index
		}
	}

	if darkIndex == -1 {
		t.Fatalf("no select.tc-select rule carries the dark picker cluster")
	}

	dark := rules[darkIndex]

	for _, nested := range []string{"&::picker-icon", "&::picker(select)", "& option:hover", "& option:checked"} {
		if !strings.Contains(dark.body, nested) {
			t.Errorf("the dark cluster lacks %q, so that part of the picker stays light in dark mode", nested)
		}
	}

	if lightHoverIndex == -1 {
		t.Fatalf("the block has no light option hover rule")
	}

	if darkIndex < lightHoverIndex {
		t.Errorf("the dark cluster (rule %d) precedes the light option hover (rule %d): at equal "+
			"specificity the light hover wins and a hovered option loses its dark background", darkIndex, lightHoverIndex)
	}
}

// stylableSelectRules returns the top-level rules of the base-select block of
// templates/custom.css.
func stylableSelectRules(t *testing.T) []stylesheetRule {
	t.Helper()

	source, err := os.ReadFile(filepath.Join("..", "templates", "custom.css"))
	if err != nil {
		t.Fatalf("read templates/custom.css: %v", err)
	}

	for _, rule := range stylesheetRules(string(source)) {
		if strings.HasPrefix(rule.selector, "@supports (appearance: base-select)") &&
			strings.Contains(rule.body, "select.tc-select") {
			return stylesheetRules(rule.body)
		}
	}

	t.Fatalf("templates/custom.css has no @supports (appearance: base-select) block for select.tc-select")

	return nil
}

// stylesheetRule is one CSS rule: its selector and the body between its braces.
type stylesheetRule struct {
	selector string
	body     string
}

// stylesheetRules splits css into its top-level rules, comments dropped: a
// rule starts after the previous rule's closing brace and runs to the brace
// that matches its own opening one. Nested blocks stay inside the body.
func stylesheetRules(css string) []stylesheetRule {
	css = stripStylesheetComments(css)

	rules := make([]stylesheetRule, 0, 8)
	depth, start, opening := 0, 0, -1

	for position, character := range css {
		switch character {
		case '{':
			if depth == 0 {
				opening = position
			}

			depth++
		case '}':
			depth--

			if depth == 0 && opening > -1 {
				rules = append(rules, stylesheetRule{
					selector: strings.TrimSpace(css[start:opening]),
					body:     css[opening+1 : position],
				})

				start = position + 1
			}
		}
	}

	return rules
}

var stylesheetCommentPattern = regexp.MustCompile(`(?s)/\*.*?\*/`)

func stripStylesheetComments(css string) string {
	return stylesheetCommentPattern.ReplaceAllString(css, "")
}

// stylesheetRuleWithSelector returns the first rule with that exact selector.
func stylesheetRuleWithSelector(rules []stylesheetRule, selector string) (stylesheetRule, bool) {
	for _, rule := range rules {
		if rule.selector == selector {
			return rule, true
		}
	}

	return stylesheetRule{}, false
}

// stylesheetOwnDeclarations returns a rule body without its nested blocks,
// so a declaration check sees what the rule itself declares.
func stylesheetOwnDeclarations(body string) string {
	var own strings.Builder

	depth := 0

	for _, character := range body {
		switch character {
		case '{':
			depth++
		case '}':
			depth--
		default:
			if depth == 0 {
				own.WriteRune(character)
			}
		}
	}

	return own.String()
}

var stylesheetPropertyPattern = regexp.MustCompile(`(?m)^[ \t]*([a-z-]+)[ \t]*:`)

func stylesheetProperties(declarations string) []string {
	matches := stylesheetPropertyPattern.FindAllStringSubmatch(declarations, -1)

	properties := make([]string, 0, len(matches))

	for _, match := range matches {
		properties = append(properties, match[1])
	}

	return properties
}

// isClosedSelectSelector reports a rule that styles the closed select
// itself: neither a pseudo-element nor an option is its subject.
func isClosedSelectSelector(selector string) bool {
	if !strings.HasPrefix(selector, "select.tc-select") {
		return false
	}

	return !strings.Contains(selector, "::") && !strings.Contains(selector, " option")
}

// isUtilityOwnedProperty reports a property the shared input class sets.
var utilityOwnedPropertyPrefixes = []string{
	"padding", "border", "background", "color", "font", "line-height", "outline",
	"box-shadow", "transition", "width", "height", "text",
}

func isUtilityOwnedProperty(property string) bool {
	for _, prefix := range utilityOwnedPropertyPrefixes {
		if strings.HasPrefix(property, prefix) {
			return true
		}
	}

	return false
}
