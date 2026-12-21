#!/usr/bin/env bash
# Pins the archive tools of the Software Center (SC-4, oros-system soft,
# system/tools.go): for each catalog "tool" whose Linux way in is
# "archive", the newest release of its GitHub repository that has a file
# matching the catalog's "asset" pattern, that file's address and its
# SHA-256 (computed from the download here, and equal to the digest GitHub
# lists for the file when it lists one). Writes the JSON file $1; the
# image never carries these tools itself.
#   scripts/tools.sh OUT.json [catalog.json]
set -euo pipefail
OUT="$1"
CAT="${2:-catalog/catalog.json}"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
auth=()
[ -n "${GITHUB_TOKEN:-}" ] && auth=(-H "Authorization: Bearer $GITHUB_TOKEN")
echo '{}' > "$T/pins.json"
jq -r '.items[] | select(.kind == "tool" and .install.linux.via == "archive")
	| [.id, .install.linux.ref, .install.linux.asset] | join("\t")' "$CAT" | tr -d '\r' > "$T/list"
while IFS=$'\t' read -r id repo asset; do
	curl -fsSL --retry 3 "${auth[@]}" -H 'Accept: application/vnd.github+json' \
		-o "$T/releases.json" "https://api.github.com/repos/$repo/releases?per_page=30"
	jq -r --arg re "$asset" 'first(.[] | select(.draft | not) | select(.prerelease | not) as $r
		| $r.assets[] | select(.name | test($re)) | [$r.tag_name, .browser_download_url, ((.digest // "") | sub("^sha256:"; ""))])
		| @tsv' "$T/releases.json" | tr -d '\r' > "$T/asset"
	read -r tag url digest < "$T/asset" || { echo "tool $id: no file matching $asset in $repo's releases" >&2; exit 1; }
	case "$url" in
		"https://github.com/$repo/releases/download/"*) ;;
		*) echo "tool $id: unexpected address $url" >&2; exit 1 ;;
	esac
	curl -fsSL --retry 3 -o "$T/file" "$url"
	sum="$(sha256sum "$T/file" | cut -d' ' -f1)"
	if [ -n "$digest" ] && [ "$digest" != "$sum" ]; then
		echo "tool $id: GitHub's digest $digest differs from the download $sum" >&2
		exit 1
	fi
	jq --arg id "$id" --arg v "$tag" --arg u "$url" --arg s "$sum" '.[$id] = {version: $v, url: $u, sha256: $s}' \
		"$T/pins.json" > "$T/next.json"
	mv "$T/next.json" "$T/pins.json"
	echo "tool $id $tag: $url $sum"
done < "$T/list"
cp "$T/pins.json" "$OUT"
