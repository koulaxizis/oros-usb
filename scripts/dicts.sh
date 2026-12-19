#!/bin/sh
# Chromium's spell-check dictionaries for Greek, German and US English
# (live test 2026-12-19: only en-US, which Chromium had fetched from
# Google). They come from Chromium's own dictionary repository at a pinned
# commit, each checked against its SHA-256 here, and go into OUT_DIR; at
# every start /etc/chromium.d/zz-oros copies a missing one into the
# profile's Dictionaries folder, so the browser never downloads one.
# Licences: el_GR GPL (Steve Stavropoulos, Evripidis Papakostas), de_DE
# LGPL (Björn Jacke, igerman98), en_US SCOWL (Kevin Atkinson); the
# README files are copied next to them.
#   scripts/dicts.sh OUT_DIR
set -eu
OUT="$1"
REPO="https://chromium.googlesource.com/chromium/deps/hunspell_dictionaries"
COMMIT="7829d0c2864eb4a17d3d28e09160621ed1f76728"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
mkdir -p "$OUT"
# gitiles serves a file as base64 with ?format=TEXT
get() {
	curl -fsSL --retry 3 -o "$T/b64" "$REPO/+/$COMMIT/$1?format=TEXT"
	base64 -d "$T/b64" > "$T/$1"
}
while read -r SUM NAME; do
	get "$NAME"
	echo "$SUM  $T/$NAME" | sha256sum -c --quiet
	[ "$(head -c 4 "$T/$NAME")" = "BDic" ] || { echo "$NAME is not a Chromium dictionary" >&2; exit 1; }
	install -m 0644 "$T/$NAME" "$OUT/$NAME"
done <<'LIST'
240777a5decb51a1d22756401d8c0155e094d39ba92360aafaaff73a1cbd328c el-GR-3-0.bdic
b9ef682c934e9ce0d4d476115e3ccd2bf17fbc5bb90572c9ebd6c933bf417b25 de-DE-3-1.bdic
b0d80e6b6c5491879365e176ecbd98074602a663429bcfcfb0a5a8375c051f13 en-US-10-2.bdic
LIST
for NAME in README_el_GR.txt README_de_DE_neu.txt README_en_US.txt; do
	get "$NAME"
	install -m 0644 "$T/$NAME" "$OUT/$NAME"
done
ls "$OUT"
