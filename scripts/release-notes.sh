#!/bin/bash
# NOTES-1: put release-notes/<tag>.md at the top of that release's
# description, between <!-- notes --> markers, above the text build.yml
# wrote (ISO instructions, beta note). Running it again replaces only the
# part between the markers, so the rest is never written twice.
# Usage: scripts/release-notes.sh <tag>...   (needs gh and GH_TOKEN)
set -euo pipefail
cd "$(dirname "$0")/.."
status=0
for tag in "$@"; do
  if ! [[ "$tag" =~ ^v[0-9A-Za-z._-]+$ ]]; then
    echo "skip: '$tag' is not a release tag" >&2; status=1; continue
  fi
  file="release-notes/$tag.md"
  if [ ! -s "$file" ]; then
    echo "skip: $file is missing or empty" >&2; status=1; continue
  fi
  if ! body="$(gh release view "$tag" --json body --jq .body)"; then
    echo "skip: no release $tag yet (build.yml adds the notes when it makes it)" >&2
    continue
  fi
  # Drop an earlier notes block; keep everything else as it was.
  rest="$(printf '%s\n' "$body" | awk '
    /^<!-- notes -->$/ { skip = 1; next }
    /^<!-- \/notes -->$/ { skip = 0; drop = 1; next }
    !skip { if (drop && $0 == "") { drop = 0; next } drop = 0; print }')"
  out="$(mktemp)"
  { echo "<!-- notes -->"; cat "$file"; echo "<!-- /notes -->"; echo; printf '%s\n' "$rest"; } > "$out"
  gh release edit "$tag" --notes-file "$out"
  rm -f "$out"
  echo "updated $tag"
done
exit $status
