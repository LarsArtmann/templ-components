#!/usr/bin/env bash
# Runs one probe page in headless Chromium and prints the decoded OUT block
# with repeated lines collapsed (first and last kept, middle counted).
# Usage: run.sh <probe.html> <dom-out.html> [extra chromium args...]
set -euo pipefail
dir="$(cd "$(dirname "$0")" && pwd)"
chromium=${CHROMIUM:-/nix/store/4p46clpf85q13snhhhmlazys6mybcnjk-chromium-158.0.8127.36/bin/chromium}
page="$1"
out="$2"
shift 2
timeout 120 "$chromium" --headless --no-sandbox --disable-gpu --allow-file-access-from-files \
	--virtual-time-budget=4000 --dump-dom "file://$dir/$page" "$@" >"$dir/$out" 2>"$dir/$out.stderr" || echo "chromium exit: $?"
python3 - "$dir/$out" <<'EOF'
import html, re, sys
src = open(sys.argv[1], encoding='utf-8').read()
m = re.search(r'<pre id="out">(.*?)</pre>', src, re.S)
if not m:
    print('NO OUT BLOCK\n' + src[:600])
    sys.exit(0)
lines = html.unescape(m.group(1)).split('\n')
printed = {}
order = []
for line in lines:
    key = re.sub(r'=.*', '', line)
    if key not in printed:
        printed[key] = [line, 1]
        order.append(key)
    else:
        printed[key][1] += 1
        printed[key][0] = line
for key in order:
    line, count = printed[key]
    print(line if count == 1 else f'{line}   [x{count}, last shown]')
EOF
