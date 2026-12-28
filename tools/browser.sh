#!/bin/sh
# Compares this package with Chrome, without a window: tools/browser.sh
set -eu
cd "$(dirname "$0")"
chrome="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
work=$(mktemp -d)
trap 'kill $jobs 2> /dev/null || true; rm -rf "$work"' EXIT
jobs=""

binx build browser.bx -o "$work/browser" > /dev/null
"$work/browser" > "$work/says" &
jobs="$!"
sleep 1

for page in http://localhost:21851/ http://localhost:21852/; do
  "$chrome" --headless=new --user-data-dir="$work/profile$(basename "$page" | tr -dc 0-9)" --no-first-run "$page" 2> /dev/null &
  jobs="$jobs $!"
done

# Three places: so many lines at the end.
for _ in $(seq 60); do
  [ "$(grep -c calls "$work/says")" = 3 ] && break
  sleep 1
done
cat "$work/says"
[ "$(grep -c " 0 not as expected" "$work/says")" = 3 ]
