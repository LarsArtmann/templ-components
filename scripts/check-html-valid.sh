#!/usr/bin/env bash
# check-html-valid.sh — W3C HTML validation over the golden corpus (M17/F075).
#
# Every *.golden snapshot is wrapped in a minimal document scaffold (unless it
# already is one) and validated with the Nu Html Checker (vnu.jar). Local runs
# and CI run the SAME build: the version is pinned in scripts/vnu-version.txt
# and this script refuses any jar that reports a different one. Every ignore
# pattern below is a DOCUMENTED staleness or framework-dialect class, with the
# reason. When the pin moves, re-triage the ignore list in the same commit
# (docs/testing/html-validation-ritual.md).
#
# Usage (java must be on PATH; `nix shell nixpkgs#jdk` provides it):
#   bash scripts/check-html-valid.sh                         # downloads the pinned jar once
#   VNU_JAR=/path/to/vnu.jar bash scripts/check-html-valid.sh # explicit jar (CI); the pin still applies
#
# Exit non-zero when any unignored error is found; prints the full report.

set -euo pipefail
cd "$(dirname "$0")/.."

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

PKG_DIRS="display feedback forms layout navigation htmx errorpage charts/echarts datastar website/internal/pages"

for g in $PKG_DIRS; do
	d="$WORK/pkg-${g//\//-}"
	mkdir -p "$d"
	i=0
	for f in "$g"/testdata/*.golden; do
		[ -e "$f" ] || continue
		i=$((i + 1))
		out="$d/$(basename "$f" .golden).html"
		if head -c 20 "$f" | grep -qi '<!doctype\|<html'; then
			cp "$f" "$out"
		else
			{
				printf '<!DOCTYPE html><html><head><title>t</title></head><body>'
				cat "$f"
				printf '</body></html>'
			} >"$out"
		fi
	done
done

# Ignored error classes (regex). The checker's --ignore does plain substring
# matching, so filtering happens here with real regexes. Every pattern is a
# DOCUMENTED validator-staleness or framework-dialect class:
#   hx-[a-z-]+" not allowed      htmx dialect attributes — not in any spec by design
#   "data-\*"...NCNames          Datastar's data-on:click colon syntax — deliberate
#   popover|popovertarget        vnu predates the Popover API (Baseline 2024)
#   closedby                     vnu predates the closedby attribute on <dialog>
#   interestfor|popovertargetaction  vnu predates Interest Invokers / popover hide actions
#                                (Chrome 134 / Firefox 141; <dialog> light dismiss)
#   fetchpriority|enterkeyhint   vnu staleness — standard attributes
#   Element "search" not allowed vnu predates the <search> element (Baseline 2023)
#   svg...as child of summary    spec disagreement; browsers+a11y treat svg in
#                                summary as phrasing content (every accordion chevron)
#   style...child of body        ViewTransitions emits a style fragment position
#   view-transition selector     vnu's body-style scoping rule treats
#     scope (must only have...)  ::view-transition-old/new(root) as matching
#                                the root element "before the parent" — but
#                                view-transition pseudos are not DOM nodes;
#                                the selectors are legal anywhere
#   CSS: Parse Error             vnu's CSS parser predates @view-transition
#   Invalid RGB function         vnu's CSS parser predates CSS Color 4 rgb(a b c / d)
#   Stray (start|end) tag        vnu's tree builder predates the customizable
#     (button|selectedcontent)   <select> (button + selectedcontent inside select)
#   media not allowed on meta    vnu predates WHATWG's theme-color media support:
#                                the spec explicitly permits media on
#                                meta[name=theme-color] ("The media attribute may
#                                be used to describe the context in which the
#                                provided color should be used")
#   aria-controls...same document  widgets reference targets their script
#                                creates on first open (command palette
#                                listbox) — a static golden cannot contain
#                                them; older checker builds emitted this
#                                check, the pinned build does not (0 hits)
#
# Every quoted token matches BOTH straight (") and curly (“”) quotes: vnu's
# message quoting changed across releases, and the pinned build moves again.
IGNORE_RE='Attribute ["“]hx-[a-z-]+["”] not allowed|["“]data-\*["”] attribute names|["“](popover|popovertarget|popovertargetaction|closedby|fetchpriority|enterkeyhint|interestfor)["”] not allowed|Element ["“]search["”] not allowed|Attribute ["“]media["”] not allowed on element ["“]meta["”]|Element ["“]svg["”] not allowed as child of element ["“]summary["”]|Element ["“]style["”] not allowed as child of element ["“]body["”]|must only have selectors that match its parent and elements after its parent|not allowed outside an ["“]@scope["”] rule in a ["“]style["”] element in ["“]body["”]|CSS: Parse Error|["“]background-color["”]: Invalid RGB function|Stray (start|end) tag ["“](button|selectedcontent)["”]|["“]aria-controls["”] attribute must point to'

# Checker pin. The validator project publishes ONE moving "latest" release
# (versioned releases stopped at 20.6.30; the tags after it carry no assets),
# so the download URL cannot name a version. The pin is enforced on content:
# whatever jar runs here (the cached download, or VNU_JAR) must report exactly
# the version in scripts/vnu-version.txt. When upstream moves, this gate fails
# loud: re-triage the ignore list, then bump the pin.
if [ ! -s scripts/vnu-version.txt ]; then
	echo "ERROR: scripts/vnu-version.txt is missing or empty; it must hold the pinned vnu version." >&2
	exit 1
fi
VNU_VERSION="$(tr -d '[:space:]' <scripts/vnu-version.txt)"
VNU_URL="https://github.com/validator/validator/releases/latest/download/vnu.jar"
PINNED_JAR="$HOME/.cache/tc/vnu-$VNU_VERSION.jar"

if ! command -v java >/dev/null 2>&1; then
	echo "ERROR: java is not on PATH; the HTML gate runs vnu.jar on the JVM." >&2
	echo "  Run: nix shell nixpkgs#jdk -c bash scripts/check-html-valid.sh" >&2
	exit 1
fi

if [ -z "${VNU_JAR:-}" ] && [ ! -f "$PINNED_JAR" ]; then
	if ! command -v curl >/dev/null 2>&1; then
		echo "ERROR: curl is not on PATH; the pinned vnu.jar (version $VNU_VERSION) is not cached yet." >&2
		echo "  Run: nix shell nixpkgs#jdk nixpkgs#curl -c bash scripts/check-html-valid.sh" >&2
		exit 1
	fi
	mkdir -p "$(dirname "$PINNED_JAR")"
	part="$(mktemp "$PINNED_JAR.XXXXXX")"
	echo "Downloading the pinned Nu Html Checker (vnu $VNU_VERSION) to $PINNED_JAR ..." >&2
	if ! curl -fsSL -o "$part" "$VNU_URL"; then
		echo "ERROR: could not download $VNU_URL" >&2
		echo "  Fix network access and re-run, or point VNU_JAR at a vnu.jar that reports version $VNU_VERSION." >&2
		exit 1
	fi
	mv "$part" "$PINNED_JAR"
fi
JAR="${VNU_JAR:-$PINNED_JAR}"

# The pin applies to every jar, including a VNU_JAR override: a different build
# would silently make the local and CI gates disagree again.
reported="$(java -jar "$JAR" --version 2>&1 | head -n 1 || true)"
if [ "${reported%% *}" != "$VNU_VERSION" ]; then
	echo "ERROR: Nu Html Checker pin mismatch: scripts/vnu-version.txt pins $VNU_VERSION, but $JAR reports: ${reported:-nothing (not a vnu.jar?)}" >&2
	echo "  When upstream's latest release moved on: re-triage the ignore list against the new build, then bump scripts/vnu-version.txt in the same commit." >&2
	echo "  A broken cached jar: delete $PINNED_JAR and re-run to download it again." >&2
	exit 1
fi

report="$(find "$WORK" -name '*.html' -print0 | xargs -0 java -jar "$JAR" 2>&1 || true)"
filtered="$(printf '%s\n' "$report" | grep 'error:' | grep -vE "$IGNORE_RE" || true)"

if [ -n "$filtered" ]; then
	printf 'HTML validation errors (after documented ignores):\n%s\n' "$filtered" >&2
	exit 1
fi

echo "HTML validation clean: $(
	cd "$WORK" && find pkg-* -name '*.html' 2>/dev/null | wc -l
) golden files, $(printf '%s\n' "$IGNORE_RE" | tr '|' '\n' | wc -l) documented ignore classes."
