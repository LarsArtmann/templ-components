#!/usr/bin/env bash
# Shared release-cut gates extracted from scripts/release.sh so
# scripts/test-release-assertions.sh can exercise them against fixtures
# without cutting a release: the step 8b tree assertions
# (assert_release_tree, bump_internal_pins) and the step 0 daemon-pause
# lease hold (hold_release_lease).
#
# Callers MUST have `set -o pipefail` active: the SIGPIPE class these
# assertions guard against (v1.12.0 cut — `git show | grep -q` exit 141 once
# the file passed the 64KB pipe buffer) only fires under pipefail, and the
# `grep -c` idiom below is the fix being pinned. Callers MUST run inside a git
# repo whose HEAD commit carries the release tree.

# assert_release_tree <version> <modfile>...
# Returns 1 unless HEAD's tree pins utils/version.go at <version>, carries the
# CHANGELOG heading and FEATURES.md version for <version>, and has no
# templ-components replace directives in any <modfile>.
assert_release_tree() {
	if [ "$#" -lt 1 ]; then
		echo "usage: assert_release_tree <version> <modfile>..." >&2
		return 1
	fi
	local version="$1"
	shift
	if [ "$(git show HEAD:utils/version.go | grep -E '^const[[:space:]]+Version' | sed -E 's/.*"([^"]+)".*/\1/')" != "$version" ]; then
		echo "Error: HEAD tree utils/version.go is not $version (daemon race?)." >&2
		return 1
	fi
	# grep -q exits at the first match, so under `set -o pipefail` the upstream
	# `git show` dies of SIGPIPE once the file exceeds the 64KB pipe buffer and
	# the pipeline reports 141 even when the match exists (v1.12.0 cut:
	# CHANGELOG.md at 155KB tripped the heading assertion and aborted pre-tag).
	# `grep -c` reads the whole input, so the pipeline exit is the match result
	# alone.
	git show HEAD:CHANGELOG.md | grep -c "^## \[${version}\] — " >/dev/null || {
		echo "Error: HEAD tree CHANGELOG.md lacks the [${version}] heading." >&2
		return 1
	}
	git show HEAD:FEATURES.md | grep -c "\*\*Version:\*\* ${version}" >/dev/null || {
		echo "Error: HEAD tree FEATURES.md version is not ${version}." >&2
		return 1
	}
	local modfile
	for modfile in "$@"; do
		if git show "HEAD:${modfile}" | grep -cE '^replace github\.com/larsartmann/templ-components[ /]' >/dev/null; then
			echo "Error: HEAD tree ${modfile} still contains templ-components replace directives." >&2
			return 1
		fi
		# Zero-commit pseudo-version guard (the v1.20.0 break): a sibling
		# require pinned at v<semver>-00010101000000-000000000000 never
		# resolves from the module proxy — any consumer bumping to the tag
		# fails with "unknown revision". It happens when a family replace
		# survives into the tagged go.mod and tidy keeps the placeholder.
		# The bare v0.0.0-00010101000000 placeholder is exempt: internal-only
		# consumers (visualtest) pin the root with it behind a local replace.
		if git show "HEAD:${modfile}" |
			grep -E '^[[:space:]]*(require[[:space:]]+)?github\.com/larsartmann/templ-components[[:alnum:]/-]*[[:space:]]+v[0-9]+\.[0-9]+\.[0-9]+-00010101000000-000000000000' |
			grep -cv 'v0\.0\.0-00010101000000-000000000000' >/dev/null; then
			echo "Error: HEAD tree ${modfile} pins a templ-components sibling at a zero-commit pseudo-version (v…-00010101000000)." >&2
			echo "The tag would be unconsumable from the module proxy (v1.20.0 break, issue #27)." >&2
			echo "Drop the family replace directives and run go mod tidy so the requires resolve to real tags, then re-cut." >&2
			return 1
		fi
	done
	return 0
}

# bump_internal_pins <version> <modfile>...
# Rewrites every require of the root module or a published sibling to
# v<version>, in place, preserving trailing comments (`// indirect`).
# The pattern matches BOTH the bare root path (no sub-path — how
# website/go.mod pins `github.com/larsartmann/templ-components`) and every
# sibling; the sub-path-only form missed the root pin and the v1.24.0 cut
# shipped a mixed v1.23.0/v1.24.0 graph there. The version must be followed
# by whitespace/EOL so the internal-only zero placeholder
# (v0.0.0-00010101000000-…, satisfied by a local replace and deliberately NOT
# bumped) is left alone.
bump_internal_pins() {
	if [ "$#" -lt 2 ]; then
		echo "usage: bump_internal_pins <version> <modfile>..." >&2
		return 1
	fi
	local version="$1"
	shift
	local modfile
	for modfile in "$@"; do
		[ -f "$modfile" ] || continue
		sed -i.bak -E \
			"s|(github\.com/larsartmann/templ-components(/[a-z/]+)?) v[0-9]+\.[0-9]+\.[0-9]+([[:space:]].*)?$|\1 v${version}\3|g" \
			"$modfile"
		rm -f "${modfile}.bak"
	done
}

# hold_release_lease <lease-path>
# The step 0 daemon-pause hold for a release cut. Returns 1 when the lease
# is absent (the caller refuses the cut) or the stamp cannot be written;
# 0 when the hold is secured.
#
# Stamping polarity (pma's inspectDaemonPause judgment, mirrored from CV's
# tq-batch.sh/tq-commit.sh stamps):
#   * a STAMPED lease (pid: <n> line) is judged by holder LIVENESS — a live
#     holder is honored at any age, a dead holder is stale immediately;
#   * an UNSTAMPED lease (the bare touch of the manual convention) is judged
#     by AGE and broken past the 30-minute stale window — a release cut with
#     govulncheck iterations outliving that window would lose the daemon
#     protection mid-cut.
# So: an unstamped lease is stamped with THIS cut's pid (the cut becomes the
# recorded live holder and keeps its protection for its whole duration); a
# lease whose stamped holder is DEAD is re-stamped with a loud line (the
# orphaned hold would be broken by pma within one cycle, resuming the daemon
# mid-cut); a lease with a LIVE foreign holder is left untouched — never
# steal another holder's pause. After the cut exits, its dead pid makes the
# lease pma-stale, so a forgotten lease self-heals instead of suppressing
# the daemon (the 15-day leak class).
hold_release_lease() {
	local lease="${1:-.tq/daemon-pause}"
	if [ ! -e "$lease" ]; then
		return 1
	fi
	local holder_pid="" line
	if [ -f "$lease" ]; then
		while IFS= read -r line || [ -n "$line" ]; do
			case "$line" in
			pid:\ *)
				holder_pid="${line#pid: }"
				break
				;;
			esac
		done <"$lease"
	fi
	case "$holder_pid" in
	'' | *[!0-9]*) holder_pid="" ;;
	esac
	if [ -n "$holder_pid" ] && kill -0 "$holder_pid" 2>/dev/null; then
		return 0
	fi
	# The pid: line must be FIRST: pma's parser reads the holder pid from
	# the first field of the content (anything else reads as unstamped and
	# falls back to the age judgment).
	{
		printf 'pid: %s\n' "$$"
		printf 'started_at: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
		printf 'holder: release.sh\n'
	} >"$lease" || {
		echo "Error: cannot stamp the daemon-pause lease $lease — the cut cannot hold the daemon pause." >&2
		return 1
	}
	if [ -n "$holder_pid" ]; then
		echo "release lease: re-stamped $lease (holder pid $holder_pid is gone) — this cut now holds the pause" >&2
	else
		echo "release lease: stamped $lease with this cut's pid — pma judges the hold by holder liveness, so a long cut keeps its protection" >&2
	fi
	return 0
}
