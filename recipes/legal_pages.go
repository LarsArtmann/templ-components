package recipes

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// legalContentsMinEntries is the number of contents entries a page needs
// before its contents list renders by default; shorter pages stay in one
// column.
const legalContentsMinEntries = 3

// legalPartyAnchor and legalSectionAnchor name the anchor targets that carry
// neither a consumer-supplied ID nor a heading that yields a slug.
const (
	legalPartyAnchor   = "legal-party"
	legalSectionAnchor = "legal-section"
)

// legalSectionView pairs a section with its resolved anchor target.
type legalSectionView struct {
	LegalSection

	ID string
}

// legalContentsEntry is one row of a legal screen's contents list.
type legalContentsEntry struct {
	ID    string
	Label string
}

// legalPage is the resolved view both legal screens render from: defaults
// applied, anchors assigned, and the contents list derived from the same
// anchors the headings carry.
type legalPage struct {
	root         utils.BaseProps
	eyebrow      string
	title        string
	intro        string
	updated      string
	related      []LegalLink
	labels       LegalLabels
	party        ResponsibleParty
	partyHeading string
	partyID      string
	facts        []ImprintFact
	rights       []string
	sections     []LegalSection
	anchored     []legalSectionView
	contents     []legalContentsEntry
	hideContents bool
}

// legalImprintView resolves ImprintProps into the shared page view.
//
//nolint:exhaustruct_v5 // constructor sets only the fields an imprint carries
func legalImprintView(props ImprintProps) legalPage {
	labels := legalLabelsWithDefaults(props.Labels)

	return resolveLegalPage(legalPage{
		root:         props.BaseProps,
		eyebrow:      props.Eyebrow,
		title:        utils.Coalesce(props.Title, labels.Imprint),
		intro:        props.Intro,
		updated:      props.Updated,
		related:      legalLinks(props.Related),
		labels:       labels,
		party:        props.Party,
		partyHeading: labels.Provider,
		facts:        props.Facts,
		sections:     sectionsWithHeadings(props.Sections),
		hideContents: props.HideContents,
	})
}

// legalPrivacyPolicyView resolves PrivacyPolicyProps into the shared page view.
//
//nolint:exhaustruct_v5 // constructor sets only the fields a privacy policy carries
func legalPrivacyPolicyView(props PrivacyPolicyProps) legalPage {
	labels := legalLabelsWithDefaults(props.Labels)

	return resolveLegalPage(legalPage{
		root:         props.BaseProps,
		eyebrow:      props.Eyebrow,
		title:        utils.Coalesce(props.Title, labels.PrivacyPolicy),
		intro:        props.Intro,
		updated:      props.Updated,
		related:      legalLinks(props.Related),
		labels:       labels,
		party:        props.Party,
		partyHeading: labels.Controller,
		rights:       props.Rights,
		sections:     sectionsWithHeadings(props.Sections),
		hideContents: props.HideContents,
	})
}

// legalLabelsWithDefaults replaces every empty label with its English default.
func legalLabelsWithDefaults(labels LegalLabels) LegalLabels {
	english := EnglishLegalLabels()

	return LegalLabels{
		Imprint:       utils.Coalesce(labels.Imprint, english.Imprint),
		PrivacyPolicy: utils.Coalesce(labels.PrivacyPolicy, english.PrivacyPolicy),
		Provider:      utils.Coalesce(labels.Provider, english.Provider),
		Controller:    utils.Coalesce(labels.Controller, english.Controller),
		Rights:        utils.Coalesce(labels.Rights, english.Rights),
		Updated:       utils.Coalesce(labels.Updated, english.Updated),
		Contents:      utils.Coalesce(labels.Contents, english.Contents),
	}
}

// sectionsWithHeadings drops the sections a legal screen cannot place: a
// section without a heading has no contents entry and no anchor.
func sectionsWithHeadings(sections []LegalSection) []LegalSection {
	kept := make([]LegalSection, 0, len(sections))

	for _, section := range sections {
		if section.Heading != "" {
			kept = append(kept, section)
		}
	}

	return kept
}

// legalLinks returns the links that carry both a label and a target.
func legalLinks(links []LegalLink) []LegalLink {
	usable := make([]LegalLink, 0, len(links))

	for _, link := range links {
		if link.Label != "" && link.Href != "" {
			usable = append(usable, link)
		}
	}

	return usable
}

// legalRightsFooter returns the rights strip of the controller card, or nil
// when the page lists no rights, so the card grows no empty footer.
func legalRightsFooter(page legalPage) templ.Component {
	if len(page.rights) == 0 {
		return nil
	}

	return legalRights(page)
}

// resolveLegalPage assigns the anchor targets of a legal page and derives its
// contents list from them, so every contents link has a heading to land on.
func resolveLegalPage(page legalPage) legalPage {
	used := make(map[string]bool, len(page.sections)+1)

	if legalPartyHasContent(page.party) {
		page.partyID = legalUniqueAnchor(legalPartyAnchor, used)
		page.contents = append(page.contents, legalContentsEntry{ID: page.partyID, Label: page.partyHeading})
	}

	anchored := make([]legalSectionView, 0, len(page.sections))

	for _, section := range page.sections {
		base := utils.Coalesce(section.ID, legalAnchorID(section.Heading), legalSectionAnchor)
		id := legalUniqueAnchor(base, used)
		anchored = append(anchored, legalSectionView{LegalSection: section, ID: id})
		page.contents = append(page.contents, legalContentsEntry{ID: id, Label: section.Heading})
	}

	page.anchored = anchored

	if page.hideContents || len(page.contents) < legalContentsMinEntries {
		page.contents = nil
	}

	return page
}

// legalPartyHasContent reports whether the party block has anything to show.
func legalPartyHasContent(party ResponsibleParty) bool {
	return party.Name != "" || len(party.Address) > 0 || party.Email != "" || party.Phone != ""
}

// legalUniqueAnchor returns base, or base with a numeric suffix once an
// earlier target on the page already uses it, and records the result.
func legalUniqueAnchor(base string, used map[string]bool) string {
	id := base

	for suffix := 2; used[id]; suffix++ {
		id = base + "-" + strconv.Itoa(suffix)
	}

	used[id] = true

	return id
}

// legalAnchorID derives a fragment identifier from a heading: lower-case,
// letters and digits kept, and every other run of characters collapsed into
// a single hyphen. A heading without letters or digits yields "".
func legalAnchorID(heading string) string {
	words := strings.FieldsFunc(strings.ToLower(heading), isLegalAnchorSeparator)

	return strings.Join(words, "-")
}

// isLegalAnchorSeparator reports whether a character ends a word of an
// anchor: everything that is neither a letter nor a digit.
func isLegalAnchorSeparator(char rune) bool {
	return !unicode.IsLetter(char) && !unicode.IsDigit(char)
}

// legalTelHref turns a phone number as printed into a tel: link target by
// keeping the leading plus and the digits.
func legalTelHref(phone string) string {
	var href strings.Builder
	href.WriteString("tel:")

	for _, char := range phone {
		if char == '+' || unicode.IsDigit(char) {
			href.WriteRune(char)
		}
	}

	return href.String()
}
