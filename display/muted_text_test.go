package display

import (
	"testing"

	"github.com/larsartmann/templ-components/utils"
)

// mutedTextOverride clears WCAG AA on light backgrounds that are not
// near-white, where the default gray-500 drops below 4.5:1.
const mutedTextOverride = "text-gray-700 dark:text-gray-300"

// mutedTextParts lists every part rendered with MutedTextClass, the margin
// it carries, and a render of the component with the per-part class set.
func mutedTextParts(t *testing.T) []struct {
	name       string
	margin     string
	overridden string
} {
	t.Helper()

	return []struct {
		name       string
		margin     string
		overridden string
	}{
		{
			name:   "EmptyState description",
			margin: "mt-2",
			overridden: utils.Render(t, EmptyState(EmptyStateProps{
				Title:            "No results",
				Description:      "Nothing matches that filter.",
				DescriptionClass: mutedTextOverride,
			})),
		},
		{
			name:   "Card subtitle",
			margin: "mt-1",
			overridden: utils.Render(t, Card(CardProps{
				Title:         "Plan",
				Subtitle:      "Billed monthly.",
				SubtitleClass: mutedTextOverride,
			})),
		},
		{
			name:   "PageHeader subtitle",
			margin: "mt-1",
			overridden: utils.Render(t, PageHeader(PageHeaderProps{
				Title:         "Users",
				Subtitle:      "Manage accounts.",
				SubtitleClass: mutedTextOverride,
			})),
		},
		{
			name:   "SectionHeading subtitle",
			margin: "mt-1",
			overridden: utils.Render(t, SectionHeading(SectionHeadingProps{
				Title:         "Experience",
				SubTitle:      "Ten years.",
				SubTitleClass: mutedTextOverride,
			})),
		},
	}
}

// TestMutedTextPartClassOverride proves each per-part class reaches its
// element: the consumer's color pair replaces the default one (tailwind-merge
// keeps the last conflicting class) while the size and margin stay.
func TestMutedTextPartClassOverride(t *testing.T) {
	t.Parallel()

	for _, part := range mutedTextParts(t) {
		t.Run(part.name, func(t *testing.T) {
			t.Parallel()

			utils.AssertContainsAll(t, part.overridden, "text-sm", part.margin, "text-gray-700", "dark:text-gray-300")
			utils.AssertNotContains(t, part.overridden, "text-gray-500")
			utils.AssertNotContains(t, part.overridden, "dark:text-gray-400")
		})
	}
}

// TestMutedTextExportedConstant pins the exported constant to the string the
// components render, so a consumer composing MutedTextClass gets the same
// classes the parts use by default.
func TestMutedTextExportedConstant(t *testing.T) {
	t.Parallel()

	utils.AssertEqual(t, "MutedTextClass", MutedTextClass, "text-sm text-gray-500 dark:text-gray-400")

	html := utils.Render(t, EmptyState(EmptyStateProps{
		Title:       "No results",
		Description: "Nothing matches that filter.",
	}))

	for _, class := range []string{"text-sm", "text-gray-500", "dark:text-gray-400"} {
		utils.AssertContains(t, html, class)
	}
}
