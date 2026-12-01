package recipes

import (
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// TestLegalContentsRender pins the contents list: every link lands on a
// heading, the list appears only on long pages, and it names itself.
func TestLegalContentsRender(t *testing.T) {
	t.Parallel()

	screens := map[string]func() string{
		"imprint": func() string {
			return utils.Render(t, Imprint(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(3)}))
		},
		"privacy policy": func() string {
			return utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
				Party:    legalFixtureParty(),
				Sections: legalFixtureSections(3),
			}))
		},
	}

	for name, render := range screens {
		t.Run(name+" contents links resolve to headings", func(t *testing.T) {
			t.Parallel()

			output := render()
			ids := map[string]bool{}

			for _, id := range legalMatches(legalElementIDRe, output) {
				ids[id] = true
			}

			links := legalMatches(legalFragmentRe, output)

			if len(links) != 8 {
				t.Fatalf("found %d contents links, want 8 (two lists of four): %v", len(links), links)
			}

			linked := map[string]bool{}

			for _, target := range links {
				if !ids[target] {
					t.Errorf("contents link #%s has no element to land on", target)
				}

				linked[target] = true
			}

			for _, want := range []string{legalPartyAnchor, "section-a", "section-b", "section-c"} {
				if !linked[want] {
					t.Errorf("contents never links to #%s", want)
				}
			}
		})
	}

	t.Run("short pages render no contents list", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, Imprint(ImprintProps{Party: legalFixtureParty(), Sections: legalFixtureSections(1)}))

		utils.AssertNotContains(t, output, "<details")
		utils.AssertNotContains(t, output, "<nav")
	})

	t.Run("the list is named after its label and hidden from print", func(t *testing.T) {
		t.Parallel()

		output := utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
			Party:    legalFixtureParty(),
			Sections: legalFixtureSections(3),
			Labels:   LegalLabels{Contents: "Inhaltsverzeichnis"},
		}))

		if got := strings.Count(output, `aria-label="Inhaltsverzeichnis"`); got != 2 {
			t.Errorf("found %d named contents landmarks, want 2 (disclosure and sidebar)", got)
		}

		if got := strings.Count(output, "print:hidden"); got != 2 {
			t.Errorf("found %d print-hidden contents wrappers, want 2", got)
		}
	})
}

// TestLegalPagesStructure pins the document outline and the root contract
// both screens share.
func TestLegalPagesStructure(t *testing.T) {
	t.Parallel()

	screens := map[string]func(utils.BaseProps) string{
		"imprint": func(root utils.BaseProps) string {
			return utils.Render(t, Imprint(ImprintProps{
				BaseProps: root,
				Party:     legalFixtureParty(),
				Sections:  legalFixtureSections(2),
			}))
		},
		"privacy policy": func(root utils.BaseProps) string {
			return utils.Render(t, PrivacyPolicy(PrivacyPolicyProps{
				BaseProps: root,
				Party:     legalFixtureParty(),
				Sections:  legalFixtureSections(2),
			}))
		},
	}

	for name, render := range screens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			output := render(utils.BaseProps{
				ID:        "legal-screen",
				Class:     "custom-legal",
				Attrs:     templ.Attributes{"data-test-root": "legal"},
				AriaLabel: "Legal information",
			})

			utils.AssertContainsAll(t, output,
				`id="legal-screen"`, `data-test-root="legal"`, `aria-label="Legal information"`, "custom-legal")

			if got := strings.Count(output, "<h1"); got != 1 {
				t.Errorf("found %d h1 headings, want exactly 1", got)
			}

			if got := strings.Count(output, "<h2"); got != 3 {
				t.Errorf("found %d h2 headings, want 3 (party block and two sections)", got)
			}

			utils.AssertNotContains(t, output, "<h3")
			utils.AssertContains(t, output, "tc-prose")
			utils.AssertContains(t, output, "break-after-avoid")
		})
	}

	t.Run("default props are the documented defaults", func(t *testing.T) {
		t.Parallel()

		if got := DefaultImprintProps(); !reflect.DeepEqual(got, ImprintProps{}) {
			t.Errorf("DefaultImprintProps() = %+v, want the zero value", got)
		}

		if got := DefaultPrivacyPolicyProps(); !reflect.DeepEqual(got, PrivacyPolicyProps{}) {
			t.Errorf("DefaultPrivacyPolicyProps() = %+v, want the zero value", got)
		}
	})
}

func TestLegalLabelsWithDefaults(t *testing.T) {
	t.Parallel()

	t.Run("zero labels are the English screen", func(t *testing.T) {
		t.Parallel()

		if got := legalLabelsWithDefaults(LegalLabels{}); got != EnglishLegalLabels() {
			t.Errorf("zero labels resolved to %+v, want %+v", got, EnglishLegalLabels())
		}
	})

	t.Run("a translation overrides only what it sets", func(t *testing.T) {
		t.Parallel()

		got := legalLabelsWithDefaults(LegalLabels{Contents: "Auf dieser Seite"})
		english := EnglishLegalLabels()

		if got.Contents != "Auf dieser Seite" {
			t.Errorf("Contents = %q, want the translation", got.Contents)
		}

		if got.Provider != english.Provider || got.Updated != english.Updated {
			t.Errorf("unset labels changed: %+v", got)
		}
	})

	t.Run("complete labels pass through", func(t *testing.T) {
		t.Parallel()

		german := GermanLegalLabels()

		if got := legalLabelsWithDefaults(german); got != german {
			t.Errorf("German labels resolved to %+v", got)
		}
	})

	t.Run("the constructors differ on every field", func(t *testing.T) {
		t.Parallel()

		english := EnglishLegalLabels()
		german := GermanLegalLabels()

		if english.Imprint == german.Imprint || english.PrivacyPolicy == german.PrivacyPolicy ||
			english.Provider == german.Provider || english.Controller == german.Controller ||
			english.Rights == german.Rights || english.Updated == german.Updated ||
			english.Contents == german.Contents {
			t.Error("GermanLegalLabels repeats an English default")
		}
	})
}

func TestLegalLinksDropUnusable(t *testing.T) {
	t.Parallel()

	links := []LegalLink{
		{Label: "Imprint", Href: "/imprint"},
		{Label: "Missing target"},
		{Href: "/privacy"},
		{},
	}

	got := legalLinks(links)

	if len(got) != 1 || got[0].Label != "Imprint" || got[0].Href != "/imprint" {
		t.Errorf("legalLinks() = %+v, want only the usable link", got)
	}
}

func TestSectionsWithHeadings(t *testing.T) {
	t.Parallel()

	sections := []LegalSection{
		{Heading: "Hosting"},
		{Paragraphs: []string{"No heading"}},
		{Heading: "Contact"},
	}

	got := sectionsWithHeadings(sections)

	if len(got) != 2 || got[0].Heading != "Hosting" || got[1].Heading != "Contact" {
		t.Errorf("sectionsWithHeadings() = %+v, want the two titled sections", got)
	}

	if cap(got) > len(sections) {
		t.Errorf("sectionsWithHeadings() over-allocated: cap %d", cap(got))
	}
}
