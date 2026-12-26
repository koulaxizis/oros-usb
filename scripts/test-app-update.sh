#!/bin/sh
# oros-app-update without a VM (APP-FIRST): the newest orOS before the
# first window of a boot, none in the middle of a session.
#   scripts/test-app-update.sh
set -eu
UPD="$(cd "$(dirname "$0")/.." && pwd)/config/includes.chroot/usr/local/bin/oros-app-update"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
FAIL=0
fail() { echo "FAIL: $*" >&2; FAIL=1; }
R="$T/home/oros"
mkdir -p "$R/data" "$T/bin"

# A fake launcher: "update-stage" stages version $NEW in app.next and
# writes update-progress.json last, as oros-portable sysupdate.go does.
cat > "$T/launcher" <<'FAKE'
#!/bin/sh
[ "$1" = update-stage ] || exit 2
[ -n "${SLOW:-}" ] && sleep "$SLOW"
mkdir -p "$R/app.next"
echo '<!doctype html>' > "$R/app.next/index.html"
echo "  var APP_VERSION = \"$NEW\";" > "$R/app.next/shell.js"
sleep 1
echo '{"done":true}' > "$R/data/update-progress.json"
FAKE
chmod +x "$T/launcher"
# nm-online: online unless OFFLINE is set
printf '#!/bin/sh\n[ -z "${OFFLINE:-}" ]\n' > "$T/bin/nm-online"; chmod +x "$T/bin/nm-online"
run() { R="$R" PATH="$T/bin:$PATH" OROS_LAUNCHER="$T/launcher" OROS_UPDATE_WAIT="${WAIT:-5}" sh "$UPD" "$@" "$R" > /dev/null; }
staged() { sed -n 's/.*APP_VERSION = "\([0-9.]*\)".*/\1/p' "$1/shell.js" 2>/dev/null; }

# Without automatic updates (no persistence partition) nothing is asked.
NEW=11.10.00 run boot
[ ! -e "$R/app.next" ] || fail "boot without OROS_APP_AUTO_UPDATE staged an orOS"

export OROS_APP_AUTO_UPDATE=1
NEW=11.10.00 run boot
[ "$(staged "$R/app.next")" = 11.10.00 ] || fail "boot did not stage the newest orOS before the first window"
grep -q "app-first: a newer orOS opens now" "$R/data/session.log" || fail "no session.log line for the boot update"
rm -rf "$R/app.next"

# Offline, or a cloud that does not answer in time: the stick starts as it is.
OFFLINE=1 NEW=11.11.00 run boot
[ ! -e "$R/app.next" ] || fail "an offline boot staged something"
grep -q "no network within" "$R/data/session.log" || fail "no line for an offline boot"
SLOW=4 WAIT=1 NEW=11.11.00 run boot
[ ! -f "$R/app.next/index.html" ] || fail "a slow download held the start past WAIT"
grep -q "no newer orOS within 1 s" "$R/data/session.log" || fail "no line for a slow boot update"
rm -rf "$R/app.next"
touch "$R/data/no-auto-update"
NEW=11.11.00 run boot
[ ! -e "$R/app.next" ] || fail "no-auto-update was not respected"
rm -f "$R/data/no-auto-update"

# In the session the launcher downloads in the background (no progress
# file newer than it): a restart then keeps the orOS it had.
sleep 1
mkdir -p "$R/app.next"; echo x > "$R/app.next/index.html"; echo '  var APP_VERSION = "11.12.00";' > "$R/app.next/shell.js"
run hold
[ ! -e "$R/app.next" ] && [ "$(staged "$R/app.hold")" = 11.12.00 ] || fail "a background download was not held at a restart in the session"
# ... and it goes in at the next boot (put back before the boot's own check).
OFFLINE=1 run boot
[ "$(staged "$R/app.next")" = 11.12.00 ] && [ ! -e "$R/app.hold" ] || fail "the held orOS did not go in at the next boot"

# The person asked for it (System › Update orOS): the restart they asked for applies it.
rm -rf "$R/app.next"
NEW=11.13.00 R="$R" "$T/launcher" update-stage
run hold
[ "$(staged "$R/app.next")" = 11.13.00 ] || fail "an update the person asked for was held"

# A newer download than the held one wins at the boot.
mkdir -p "$R/app.hold"; echo x > "$R/app.hold/index.html"; echo '  var APP_VERSION = "11.12.00";' > "$R/app.hold/shell.js"
OFFLINE=1 run boot
[ "$(staged "$R/app.next")" = 11.13.00 ] && [ ! -e "$R/app.hold" ] || fail "an older held copy replaced a newer download"

[ "$FAIL" = 0 ] && echo "oros-app-update: all checks passed"
exit "$FAIL"
