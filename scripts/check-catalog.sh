#!/usr/bin/env bash
# Checks the software center's catalog against the real sources, so a
# renamed app, a withdrawn add-on or a moved model fails CI and not a
# person's click (oros-system soft.go, addons.go, ai.go):
#   - every Flathub app exists on Flathub (tools from Flathub too);
#   - every tool's winget package is in microsoft/winget-pkgs, and every
#     Windows archive tool's release still has its file (SC-4, tools.go);
#   - every add-on is on the Chrome Web Store and is a Manifest V3
#     extension (Chromium no longer runs V2 ones);
#   - every model is in Ollama's library, about as large as the catalog says,
#     and so are the local AI's own models (aiModels in system/ai.go);
#   - GE-Proton's newest release still has the archive and checksum that
#     oros-system proton --update takes (proton.go).
#   scripts/check-catalog.sh [catalog.json] [ai.go]
set -euo pipefail
CAT="${1:-catalog/catalog.json}"
AIGO="${2:-$(dirname "$0")/../system/ai.go}"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
bad=0
fail() { echo "FAIL $*"; bad=1; }

for id in $(jq -r '.items[] | if .kind == "flatpak" then .id elif .kind == "tool" and .install.linux.via == "flatpak" then .install.linux.ref else empty end' "$CAT"); do
	code="$(curl -sS -o "$T/app.json" -w '%{http_code}' --retry 3 "https://flathub.org/api/v2/appstream/$id")"
	if [ "$code" = 200 ] && jq -e '.id' "$T/app.json" > /dev/null 2>&1; then
		echo "ok flathub $id: $(jq -r '.name' "$T/app.json")"
	else
		fail "flathub $id: HTTP $code"
	fi
done

for id in $(jq -r '.items[] | select(.kind == "addon") | .id' "$CAT"); do
	rm -rf "$T/crx" "$T/x.crx"
	if ! curl -fsSL --retry 3 -o "$T/x.crx" \
		"https://clients2.google.com/service/update2/crx?response=redirect&prodversion=142.0.0.0&acceptformat=crx2,crx3&x=id%3D$id%26uc"; then
		fail "add-on $id: not on the Chrome Web Store"
		continue
	fi
	# A CRX is a zip with a header in front; unzip skips it with a warning.
	mkdir -p "$T/crx"
	unzip -qo "$T/x.crx" manifest.json -d "$T/crx" 2>/dev/null || true
	if [ ! -s "$T/crx/manifest.json" ]; then
		fail "add-on $id: no manifest"
	elif jq -e '.manifest_version == 3' "$T/crx/manifest.json" > /dev/null; then
		echo "ok add-on $id: $(jq -r '.name' "$T/crx/manifest.json") $(jq -r '.version' "$T/crx/manifest.json") (MV3)"
	else
		fail "add-on $id: Manifest V$(jq -r '.manifest_version' "$T/crx/manifest.json")"
	fi
done

{
	jq -r '.models[] | "\(.name) \(.mb)"' "$CAT"
	sed -nE 's/^\t\{"([a-z0-9._-]+:[a-z0-9._-]+)", ([0-9]+),.*/\1 \2/p' "$AIGO"
} > "$T/models"
[ "$(grep -c '^qwen' "$T/models")" -ge 4 ] || fail "no local AI models read from $AIGO"
while read -r name mb; do
	repo="${name%%:*}"
	tag="${name#*:}"
	if ! curl -fsSL --retry 3 -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' \
		-o "$T/m.json" "https://registry.ollama.ai/v2/library/$repo/manifests/$tag"; then
		echo "FAIL model $name: not in Ollama's library"
		echo 1 > "$T/bad"
		continue
	fi
	real="$(jq '[.layers[].size] | add / 1000000 | floor' "$T/m.json")"
	if [ "$real" -lt $((mb * 8 / 10)) ] || [ "$real" -gt $((mb * 12 / 10)) ]; then
		echo "FAIL model $name: $real MB, the catalog says $mb"
		echo 1 > "$T/bad"
	else
		echo "ok model $name: $real MB"
	fi
done < "$T/models"

auth=()
[ -n "${OROS_GITHUB_TOKEN:-}" ] && auth=(-H "Authorization: Bearer $OROS_GITHUB_TOKEN")
for ref in $(jq -r '.items[] | select(.kind == "tool" and .install.windows.via == "winget") | .install.windows.ref' "$CAT"); do
	first="$(printf %s "${ref:0:1}" | tr '[:upper:]' '[:lower:]')"
	code="$(curl -sS -o "$T/wg.json" -w '%{http_code}' --retry 3 "${auth[@]}" -H 'Accept: application/vnd.github+json' \
		"https://api.github.com/repos/microsoft/winget-pkgs/contents/manifests/$first/${ref//.//}")"
	if [ "$code" = 200 ] && jq -e 'type == "array" and length > 0' "$T/wg.json" > /dev/null; then
		echo "ok winget $ref: $(jq -r '[.[] | select(.type == "dir") | .name] | last' "$T/wg.json")"
	elif [ "$code" = 403 ] || [ "$code" = 429 ]; then
		echo "skip winget $ref: GitHub's rate limit (HTTP $code)"
	else
		fail "winget $ref: HTTP $code"
	fi
done
jq -r '.items[] | select(.kind == "tool" and .install.windows.via == "archive") | [.id, .install.windows.ref, .install.windows.asset] | join("\t")' "$CAT" \
	| tr -d '\r' > "$T/winarch"
while IFS=$'\t' read -r id repo asset; do
	code="$(curl -sS -o "$T/rel.json" -w '%{http_code}' --retry 3 "${auth[@]}" -H 'Accept: application/vnd.github+json' \
		"https://api.github.com/repos/$repo/releases?per_page=30")"
	if [ "$code" = 200 ] && jq -e --arg re "$asset" '[.[] | select(.prerelease | not) | .assets[] | select(.name | test($re))] | length > 0' "$T/rel.json" > /dev/null; then
		echo "ok Windows archive $id: $repo"
	elif [ "$code" = 403 ] || [ "$code" = 429 ]; then
		echo "skip Windows archive $id: GitHub's rate limit (HTTP $code)"
	else
		fail "Windows archive $id: no file matching $asset in $repo (HTTP $code)"
	fi
done < "$T/winarch"
code="$(curl -sS -o "$T/ge.json" -w '%{http_code}' --retry 3 "${auth[@]}" -H 'Accept: application/vnd.github+json' \
	https://api.github.com/repos/GloriousEggroll/proton-ge-custom/releases/latest)"
tag="$(jq -r '.tag_name // empty' "$T/ge.json" 2>/dev/null || true)"
if [ "$code" = 200 ] && [[ "$tag" =~ ^GE-Proton[0-9]{1,3}-[0-9]{1,4}$ ]] \
	&& jq -e --arg t "$tag" '[.assets[].name] | (index($t + "-x86_64.tar.gz") and index($t + "-x86_64.sha512sum")) or (index($t + ".tar.gz") and index($t + ".sha512sum"))' "$T/ge.json" > /dev/null; then
	echo "ok GE-Proton $tag: $(jq -r '[.assets[].name] | join(", ")' "$T/ge.json")"
elif [ "$code" = 403 ] || [ "$code" = 429 ]; then
	echo "skip GE-Proton: GitHub's rate limit (HTTP $code)"
else
	fail "GE-Proton latest release: HTTP $code, tag '$tag', archive or checksum missing ($(jq -r '[.assets[]?.name] | join(", ")' "$T/ge.json" 2>/dev/null || true))"
fi

[ -f "$T/bad" ] && bad=1
exit "$bad"
