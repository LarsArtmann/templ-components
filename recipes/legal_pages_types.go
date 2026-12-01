package recipes

import (
	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

// ResponsibleParty is the person or entity legally responsible for a site:
// the provider an Imprint identifies and the controller a PrivacyPolicy
// names. Pass the same value to both screens so they can never disagree
// about who runs the site.
type ResponsibleParty struct {
	// Name is the legal name including its legal form, e.g. "Acme GmbH".
	Name string
	// Address holds the postal address, one line per entry.
	Address []string
	// Email renders as a mailto: link.
	Email string
	// Phone renders as a tel: link.
	Phone string
}

// ImprintFact is one labelled disclosure of an Imprint beside the party
// identity: the representatives, the commercial register, the VAT ID, and the
// other entries that depend on the provider's legal form.
type ImprintFact struct {
	// Label names the disclosure, e.g. "Commercial register".
	Label string
	// Value is the disclosed text. Empty falls back to Href as the link text.
	Value string
	// Href, when set, renders the value as a link, e.g. to the register entry.
	Href string
}

// LegalLink is a reference to a related document: a processor's privacy
// policy, a supervisory authority, or the sibling legal page.
type LegalLink struct {
	// Label is the visible link text.
	Label string
	// Href is the link target.
	Href string
}

// LegalSection is one anchored block of a legal screen: a heading with its
// prose and references.
type LegalSection struct {
	// ID is the anchor target. Empty derives a slug from Heading, unique on
	// the page.
	ID string
	// Heading renders as an h2 and names the section in the contents list.
	// Required: a section without a heading is not rendered.
	Heading string
	// Paragraphs are plain-text paragraphs, rendered in order and HTML-escaped.
	Paragraphs []string
	// Links render as a reference list after the paragraphs.
	Links []LegalLink
	// Body, when set, renders rich content such as lists or tables after Links.
	Body templ.Component
}

// LegalLabels carries the fixed interface strings of the legal screens. Every
// field falls back to its English default when empty, so the zero value is the
// English screen and a translation overrides only what it needs.
type LegalLabels struct {
	// Imprint is the default title of the Imprint screen.
	Imprint string
	// PrivacyPolicy is the default title of the PrivacyPolicy screen.
	PrivacyPolicy string
	// Provider heads the party block of an Imprint.
	Provider string
	// Controller heads the party block of a PrivacyPolicy.
	Controller string
	// Rights heads the rights list of a PrivacyPolicy.
	Rights string
	// Updated precedes the Updated value, e.g. "Last updated".
	Updated string
	// Contents titles the page's contents list.
	Contents string
}

const (
	legalLabelImprint       = "Imprint"
	legalLabelPrivacyPolicy = "Privacy Policy"
	legalLabelProvider      = "Provider"
	legalLabelController    = "Responsible controller"
	legalLabelRights        = "Your rights"
	legalLabelUpdated       = "Last updated"
	legalLabelContents      = "On this page"
)

const (
	legalLabelGermanImprint       = "Impressum"
	legalLabelGermanPrivacyPolicy = "Datenschutzerklärung"
	legalLabelGermanProvider      = "Anbieter"
	legalLabelGermanController    = "Verantwortlicher"
	legalLabelGermanRights        = "Ihre Rechte"
	legalLabelGermanUpdated       = "Zuletzt aktualisiert"
	legalLabelGermanContents      = "Auf dieser Seite"
)

// EnglishLegalLabels returns the default labels of the legal screens.
func EnglishLegalLabels() LegalLabels {
	return LegalLabels{
		Imprint:       legalLabelImprint,
		PrivacyPolicy: legalLabelPrivacyPolicy,
		Provider:      legalLabelProvider,
		Controller:    legalLabelController,
		Rights:        legalLabelRights,
		Updated:       legalLabelUpdated,
		Contents:      legalLabelContents,
	}
}

// GermanLegalLabels returns the labels of the legal screens in German.
func GermanLegalLabels() LegalLabels {
	return LegalLabels{
		Imprint:       legalLabelGermanImprint,
		PrivacyPolicy: legalLabelGermanPrivacyPolicy,
		Provider:      legalLabelGermanProvider,
		Controller:    legalLabelGermanController,
		Rights:        legalLabelGermanRights,
		Updated:       legalLabelGermanUpdated,
		Contents:      legalLabelGermanContents,
	}
}

// ImprintProps configures a recipes.Imprint screen.
type ImprintProps struct {
	utils.BaseProps

	// Party is the provider the imprint identifies. Required: the party block
	// is skipped when Party is empty.
	Party ResponsibleParty
	// Eyebrow renders as a small overline above the title, e.g. "Legal".
	Eyebrow string
	// Title renders as the page h1. Empty falls back to Labels.Imprint.
	Title string
	// Intro renders as lead text under the title.
	Intro string
	// Updated renders beside a calendar icon under the title, e.g.
	// "9 November 2026".
	Updated string
	// Related links render under the title, e.g. to the privacy policy.
	Related []LegalLink
	// Facts render beside the party identity.
	Facts []ImprintFact
	// Sections render after the party block.
	Sections []LegalSection
	// Labels carries the fixed interface strings. The zero value is English.
	Labels LegalLabels
	// HideContents removes the contents list, which renders by default once
	// the page has three or more entries.
	HideContents bool
}

// DefaultImprintProps returns sensible defaults (empty).
func DefaultImprintProps() ImprintProps {
	return ImprintProps{} //nolint:exhaustruct_v5 // constructor intentionally sets only non-zero defaults
}

// PrivacyPolicyProps configures a recipes.PrivacyPolicy screen.
type PrivacyPolicyProps struct {
	utils.BaseProps

	// Party is the controller the policy names. Required: the controller
	// block is skipped when Party is empty.
	Party ResponsibleParty
	// Eyebrow renders as a small overline above the title, e.g. "Legal".
	Eyebrow string
	// Title renders as the page h1. Empty falls back to Labels.PrivacyPolicy.
	Title string
	// Intro renders as lead text under the title.
	Intro string
	// Updated renders beside a calendar icon under the title, e.g.
	// "9 November 2026".
	Updated string
	// Related links render under the title, e.g. to the imprint.
	Related []LegalLink
	// Rights render as a highlighted list on the controller block, e.g.
	// "Access" or "Erasure".
	Rights []string
	// Sections render after the controller block.
	Sections []LegalSection
	// Labels carries the fixed interface strings. The zero value is English.
	Labels LegalLabels
	// HideContents removes the contents list, which renders by default once
	// the page has three or more entries.
	HideContents bool
}

// DefaultPrivacyPolicyProps returns sensible defaults (empty).
func DefaultPrivacyPolicyProps() PrivacyPolicyProps {
	return PrivacyPolicyProps{} //nolint:exhaustruct_v5 // constructor intentionally sets only non-zero defaults
}
