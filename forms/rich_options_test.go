package forms

import (
	"testing"

	"github.com/larsartmann/templ-components/icons"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

func TestSelectRichStylableOptions(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, Select(SelectProps{
		ID:       "contact",
		Name:     "contact",
		Label:    "Contact",
		Stylable: true,
		Options: []SelectOption{
			{
				Value:       "ada",
				Label:       "Ada Lovelace",
				Description: "ada@example.com",
				Initials:    "AL",
				Badge:       "person",
				Selected:    true,
			},
			{
				Value:       "acme",
				Label:       "Acme GmbH",
				Description: "acme.example",
				Icon:        icons.BuildingOffice2,
				Badge:       "company",
			},
		},
	}))

	utils.AssertContainsAll(t, output,
		"data-tc-option-row", "data-tc-option-desc", "ada@example.com", "AL",
		"data-tc-option-badge", "person", "company", "acme.example", "aria-hidden=\"true\"",
	)
}

func TestSelectRichFieldsStayHiddenOnPlainSelect(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, Select(SelectProps{
		Name:  "contact",
		Label: "Contact",
		Options: []SelectOption{
			{Value: "ada", Label: "Ada Lovelace", Description: "ada@example.com", Initials: "AL", Badge: "person"},
		},
	}))

	utils.AssertContains(t, output, "Ada Lovelace")
	utils.AssertNotContains(t, output, "data-tc-option-row")
	utils.AssertNotContains(t, output, "ada@example.com")
}

func TestComboboxRichGroupsAndSelection(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, Combobox(ComboboxProps{
		ID:        "entity",
		Name:      "entity",
		Label:     "Entity",
		Value:     "ada",
		EmptyText: "Nothing here",
		Groups: []ComboboxGroup{
			{Label: "People", Options: []ComboboxOption{
				{
					Value:       "ada",
					Label:       "Ada Lovelace",
					Description: "ada@example.com",
					Initials:    "AL",
					Badge:       "person",
					Keywords:    "math pioneer",
				},
				{Value: "old", Label: "Old Friend", Disabled: true},
			}},
			{Label: "Companies", Options: []ComboboxOption{
				{
					Value:       "acme",
					Label:       "Acme GmbH",
					Description: "acme.example",
					Icon:        icons.BuildingOffice2,
					Badge:       "company",
				},
			}},
		},
	}))

	utils.AssertContainsAll(t, output,
		"People", "Companies", "data-combobox-group",
		"data-combobox-media", "data-combobox-description=\"ada@example.com\"",
		"data-combobox-keywords=\"math pioneer\"", "ada@example.com", "AL",
		"person", "company", "data-combobox-check",
		"data-combobox-selected=\"true\"", `value="ada"`,
		"aria-disabled=\"true\"", "Nothing here",
		"data-combobox-selected-label=\"Ada Lovelace\"",
		"tcComboboxAttached", "Choose an option from the list.",
	)
	utils.AssertContains(t, output, `aria-selected="true"`)
}

func TestComboboxEmptyTextDefaults(t *testing.T) {
	t.Parallel()

	output := utils.Render(t, Combobox(ComboboxProps{
		ID:      "empty-default",
		Name:    "x",
		Options: []ComboboxOption{{Value: "a", Label: "A"}},
	}))
	utils.AssertContains(t, output, "No matches")
}

func TestGoldenSweepComboboxRich(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "combobox_rich_groups", HTML: utils.Render(t, Combobox(ComboboxProps{
			ID: "contact", Name: "contact", Label: "Contact", Value: "ada",
			Placeholder: "Search people or companies...",
			Groups: []ComboboxGroup{
				{Label: "People", Options: []ComboboxOption{
					{
						Value:       "ada",
						Label:       "Ada Lovelace",
						Description: "ada@example.com",
						Initials:    "AL",
						Badge:       "person",
					},
					{
						Value:       "grace",
						Label:       "Grace Hopper",
						Description: "grace@example.com",
						Initials:    "GH",
						Badge:       "person",
					},
				}},
				{Label: "Companies", Options: []ComboboxOption{
					{
						Value:       "acme",
						Label:       "Acme GmbH",
						Description: "acme.example",
						Icon:        icons.BuildingOffice2,
						Badge:       "company",
					},
				}},
			},
		}))},
	})
}

func TestGoldenRichStylableSelect(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{Name: "stylable_select_rich", HTML: utils.Render(t, Select(SelectProps{
			ID: "entity", Name: "entity", Label: "Entity", Stylable: true,
			Options: []SelectOption{
				{
					Value:       "ada",
					Label:       "Ada Lovelace",
					Description: "ada@example.com",
					Initials:    "AL",
					Badge:       "person",
					Selected:    true,
				},
				{
					Value:       "acme",
					Label:       "Acme GmbH",
					Description: "acme.example",
					Icon:        icons.BuildingOffice2,
					Badge:       "company",
				},
			},
		}))},
	})
}
