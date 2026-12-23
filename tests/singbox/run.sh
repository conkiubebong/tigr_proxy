#!/bin/sh
# Usage: ./run.sh /path/to/sing-box   (after build.ps1)
set -e
engine=$1
here=$(cd "$(dirname "$0")" && pwd)
check=$here/work/check
pids=""
trap 'kill $pids 2>/dev/null || true' EXIT
"$check" echo & pids="$pids $!"
"$check" serve auth & pids="$pids $!"
"$check" serve & pids="$pids $!"
"$engine" run -c "$here/engine.json" & pids="$pids $!"
sleep 1
"$check" probe "$("$engine" version | head -1)"
