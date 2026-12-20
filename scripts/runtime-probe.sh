#!/usr/bin/env bash
# Runs one behaviour probe page headlessly and prints its decoded OUT block
# with repeated lines collapsed. The pages and the pinned bundle snapshots
# live in docs/research/evidence/datastar-behaviour-probe/ (README.md lists
# them); the runner writes its *.dom.html output beside the page (gitignored).
#
# Usage: scripts/runtime-probe.sh <probe.html> [extra chromium args...]
# Example: scripts/runtime-probe.sh ds-probe.html
# Chromium comes from $CHROMIUM, then from PATH (chromium, chromium-browser),
# then from `nix shell nixpkgs#chromium`.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
page="${1:?usage: runtime-probe.sh <probe.html> [chromium args...]}"
shift

if [ -z "${CHROMIUM:-}" ]; then
	if command -v chromium >/dev/null 2>&1; then
		export CHROMIUM
		CHROMIUM="$(command -v chromium)"
	elif command -v chromium-browser >/dev/null 2>&1; then
		export CHROMIUM
		CHROMIUM="$(command -v chromium-browser)"
	else
		exec nix shell nixpkgs#chromium --command bash "$root/scripts/runtime-probe.sh" "$page" "$@"
	fi
fi

exec bash "$root/docs/research/evidence/datastar-behaviour-probe/run.sh" "$page" "${page%.html}.dom.html" "$@"
