#!/usr/bin/env bash
# Fixture test for the release-cut tree assertions
# (scripts/lib-release-assertions.sh, release.sh step 8b).
#
# Builds a throwaway git repo in a tmpdir and runs the real assertion function
# against it — no templ, no Go toolchain, no network; finishes in well under a
# second, so it can run in CI for pennies.
#
# The CHANGELOG fixture deliberately exceeds the 64KB pipe buffer with the
# heading at the TOP (real CHANGELOGs are newest-first), reproducing the
# v1.12.0 SIGPIPE geometry — see the comment at the fixture. The tmpdir is
# left for tmpfs cleanup (the house rule bans rm, and the dir was created
# seconds earlier).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib-release-assertions.sh
source "${SCRIPT_DIR}/lib-release-assertions.sh"

TMP="$(mktemp -d)"
cd "$TMP"
# A hook exports GIT_DIR/GIT_INDEX_FILE for the REAL repository: inherited
# here, git init and git config would rewrite that repository instead of
# the fixture (2026-11-29: a pre-commit run left a test user and disabled
# signing in the repo config). The fixture must be hermetic.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
git init -q
git config user.email test@example.com
git config user.name fixture

VERSION="9.9.9"
mkdir utils
cat >utils/version.go <<EOF
package utils

const Version = "${VERSION}"
EOF
# Heading EARLY, bulk after — real CHANGELOGs are newest-first, and this is
# the v1.12.0 SIGPIPE geometry: grep finds the match in the first bytes and
# exits while `git show` is still pumping ~150KB through the 64KB pipe. A
# `grep -q` regression then kills the pipeline with 141 under pipefail and
# the positive cases below fail. (Heading at the END would let grep read to
# EOF and never SIGPIPE — the fixture would test nothing.)
{
	echo "## [${VERSION}] — 2026-09-03"
	echo ""
	head -c 150000 /dev/zero | tr '\0' '#'
	echo ""
} >CHANGELOG.md
echo "**Version:** ${VERSION}" >FEATURES.md
cat >go.mod <<'EOF'
module github.com/larsartmann/templ-components

go 1.26.7
EOF
cat >utils/go.mod <<EOF
module github.com/larsartmann/templ-components/utils

go 1.26.7
EOF
mkdir -p errorpage
cat >errorpage/go.mod <<EOF
module github.com/larsartmann/templ-components/errorpage

go 1.26.7
EOF
mkdir -p icons
cat >icons/go.mod <<EOF
module github.com/larsartmann/templ-components/icons

go 1.26.7

replace github.com/larsartmann/templ-components/utils => ../utils
EOF
git add -A
git commit -qm fixture

pass=0
fail=0
expect_ok() {
	if assert_release_tree "$@" >/dev/null 2>&1; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "FAIL (expected ok): assert_release_tree $*" >&2
	fi
}
expect_err() {
	if assert_release_tree "$@" >/dev/null 2>&1; then
		fail=$((fail + 1))
		echo "FAIL (expected error): assert_release_tree $*" >&2
	else
		pass=$((pass + 1))
	fi
}

# Positive: clean tree, version files agree. The >64KB CHANGELOG with the
# heading past the pipe buffer is the SIGPIPE regression pin.
expect_ok "$VERSION" go.mod utils/go.mod errorpage/go.mod
expect_ok "$VERSION" go.mod utils/go.mod
# Negative: wrong version everywhere.
expect_err "0.0.1" go.mod utils/go.mod errorpage/go.mod
# Negative: a leaked replace directive in one module file.
expect_err "$VERSION" go.mod utils/go.mod icons/go.mod

# Negative: a sibling pinned at a zero-commit pseudo-version — the v1.20.0
# break (issue #27): a surviving family replace kept the placeholder through
# tidy, and the tag was unconsumable from the module proxy.
mkdir -p charts/echarts
cat >charts/echarts/go.mod <<EOF
module github.com/larsartmann/templ-components/charts/echarts

go 1.26.7

require github.com/larsartmann/templ-components/utils v1.20.0-00010101000000-000000000000
EOF
git add -A
git commit -qm poisoned-sibling
expect_err "$VERSION" go.mod utils/go.mod charts/echarts/go.mod

# Exempt: the bare v0.0.0-00010101000000 placeholder (the internal-only
# visualtest shape) must NOT trip the guard.
cat >charts/echarts/go.mod <<EOF
module github.com/larsartmann/templ-components/charts/echarts

go 1.26.7

require github.com/larsartmann/templ-components/utils v0.0.0-00010101000000-000000000000
EOF
git add -A
git commit -qm placeholder-exempt
expect_ok "$VERSION" go.mod utils/go.mod charts/echarts/go.mod

# Positive again: the sibling pinned at a real tag (the healthy release
# shape — requires resolve from the proxy).
cat >charts/echarts/go.mod <<EOF
module github.com/larsartmann/templ-components/charts/echarts

go 1.26.7

require github.com/larsartmann/templ-components/utils v${VERSION}
EOF
git add -A
git commit -qm clean-sibling
expect_ok "$VERSION" go.mod utils/go.mod charts/echarts/go.mod

# bump_internal_pins: the v1.24.0 gap. website/go.mod pins the BARE root path
# (no sub-path); the sub-path-only pattern left it on the previous release
# while every sibling moved, so the committed graph disagreed with the tag.
# The internal-only zero placeholder must stay untouched, and a trailing
# `// indirect` comment must survive the rewrite.
cat >pin-bump.mod <<EOF
require (
    github.com/larsartmann/templ-components v1.2.3
    github.com/larsartmann/templ-components/utils v1.2.3
    github.com/larsartmann/templ-components/htmx v1.2.3 // indirect
    github.com/larsartmann/templ-components v0.0.0-00010101000000-000000000000
)
replace github.com/larsartmann/templ-components => ../
EOF
bump_internal_pins "${VERSION}" pin-bump.mod
expect_line() {
	if grep -qxF "$1" pin-bump.mod; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "FAIL (missing line): $1" >&2
	fi
}
expect_line "    github.com/larsartmann/templ-components v${VERSION}"
expect_line "    github.com/larsartmann/templ-components/utils v${VERSION}"
expect_line "    github.com/larsartmann/templ-components/htmx v${VERSION} // indirect"
expect_line "    github.com/larsartmann/templ-components v0.0.0-00010101000000-000000000000"
expect_line "replace github.com/larsartmann/templ-components => ../"

echo "release-assertions: ${pass} passed, ${fail} failed"
[ "$fail" -eq 0 ]
