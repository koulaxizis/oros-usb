#!/bin/bash
# Checks scripts/release-notes.sh against a stand-in gh: the notes go on
# top once, a second run replaces them, the rest of the text stays.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin" "$tmp/repo/scripts" "$tmp/repo/release-notes"
cp "$here/scripts/release-notes.sh" "$tmp/repo/scripts/"
printf 'Write the ISO to a USB stick.\n' > "$tmp/body"
cat > "$tmp/bin/gh" <<STUB
#!/bin/bash
case "\$1 \$2" in
  "release view") [ "\$3" = v1.0.0 ] || exit 1; cat "$tmp/body" ;;
  "release edit") cp "\$5" "$tmp/body" ;;
esac
STUB
chmod +x "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH"
cd "$tmp/repo"
printf '## New\n\n- one\n' > release-notes/v1.0.0.md
scripts/release-notes.sh v1.0.0 >/dev/null
printf '## Newer\n\n- two\n' > release-notes/v1.0.0.md
scripts/release-notes.sh v1.0.0 >/dev/null
want=$'<!-- notes -->\n## Newer\n\n- two\n<!-- /notes -->\n\nWrite the ISO to a USB stick.'
got="$(cat "$tmp/body")"
[ "$got" = "$want" ] || { echo "FAIL: body is"; printf '%s\n' "$got"; exit 1; }
# A tag with no release yet is not an error; a bad name and a missing file are.
printf 'x\n' > release-notes/v2.0.0.md
scripts/release-notes.sh v2.0.0 2>/dev/null
! scripts/release-notes.sh 'v1;rm' 2>/dev/null
! scripts/release-notes.sh v3.0.0 2>/dev/null
echo "release notes: ok"
