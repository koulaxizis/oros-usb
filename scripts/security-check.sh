#!/usr/bin/env bash
# Lists the packages of a released orOS USB image that Debian's security
# archive has a newer version of (security.yml decides from this list
# whether to publish a security release).
#   security-check.sh <orOS-USB-x-packages.txt> <Packages> [<Packages> ...]
# packages.txt is the release's list (sources-manifest.sh: package, version,
# source, source version, tab separated); each Packages file is a
# decompressed index of trixie-security. Output: package, released version,
# security version, tab separated, one line each. Needs dpkg.
set -euo pipefail
[ $# -ge 2 ] || { echo "usage: $0 packages.txt Packages..." >&2; exit 2; }
LIST="$1"; shift

# name<TAB>version of every package in the security indexes (the highest
# one when a name appears more than once)
sec="$(mktemp)"
trap 'rm -f "$sec"' EXIT
awk 'BEGIN { RS = ""; FS = "\n" }
	{ p = ""; v = ""
	  for (i = 1; i <= NF; i++) {
		if ($i ~ /^Package: /) p = substr($i, 10)
		else if ($i ~ /^Version: /) v = substr($i, 10)
	  }
	  if (p != "" && v != "") print p "\t" v }' "$@" | sort > "$sec"

# Only names in both lists are compared (dpkg's own version rules).
awk -F'\t' 'NR == FNR { sec[$1] = sec[$1] ? sec[$1] "\n" $2 : $2; next }
	{ n = $1; sub(/:.*/, "", n); if (n in sec) { split(sec[n], vs, "\n"); for (i in vs) print n "\t" $2 "\t" vs[i] } }' \
	"$sec" "$LIST" | sort -u |
while IFS=$'\t' read -r name have new; do
	if dpkg --compare-versions "$new" gt "$have"; then
		printf '%s\t%s\t%s\n' "$name" "$have" "$new"
	fi
done | sort -u
