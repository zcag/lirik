#!/bin/sh
# The version.json beside dist/lirik.apk: its version as app/build.gradle.kts counts it, its notes the last commits
# that touched the app, each with the version it came in at.
set -e
cd "$(dirname "$0")"
base=$(cat version-base)
n=$(git rev-list --count HEAD)
notes=$(git log -20 --format='%H %s' -- . ':!version-json.sh' | while read -r sha text; do printf '%s\t%s\n' "$(($(git rev-list --count "$sha") + base))" "$text"; done |
  jq -Rnc '[inputs | split("\t") | { v: (.[0] | tonumber), text: (.[1:] | join(" ")) }]')
jq -nc --argjson n "$n" --argjson base "$base" --arg sha "$( (sha256sum 2>/dev/null || shasum -a 256) < dist/lirik.apk | cut -d' ' -f1)" --argjson size "$(wc -c < dist/lirik.apk)" --argjson notes "$notes" \
  '{ versionCode: ($n + $base), versionName: "1.\($n)", apk: "/app/lirik.apk", sha256: $sha, size: $size, notes: $notes }'
