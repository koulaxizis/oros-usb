#!/usr/bin/env bash
# WIN-1: open windows over orOS on a real labwc (headless, no VM), with
# the image's labwc settings (config/.../oros-labwc) and a real Chrome:
#  - orOS's window (an --app window on localhost:47800) has no title bar,
#    the Internet window (a normal browser window) has labwc's, with
#    Minimize (checked on the screen's pixels: the theme's title colour);
#  - "oros-system windows" lists both, minimizes the Internet window and
#    brings it back;
#  - a Claude window (foot with the app id "claude") is minimized and
#    brought back; orOS keeps (or gets back) the whole screen.
#   scripts/test-windows.sh <oros-system binary> [out dir]
# Needs labwc, grim, foot, python3 and google-chrome (or CHROME=...).
set -euo pipefail

BIN="$(realpath "$1")"
OUT="${2:-test-out/windows}"
CONF="$(cd "$(dirname "$0")/.." && pwd)/config/includes.chroot/etc/xdg/oros-labwc"
CHROME="${CHROME:-$(command -v google-chrome || command -v chromium)}"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
TMP="$(mktemp -d)"
export XDG_RUNTIME_DIR="$TMP/run"
mkdir -m 700 "$XDG_RUNTIME_DIR"
export WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman WLR_HEADLESS_OUTPUTS=1
unset WAYLAND_DISPLAY DISPLAY

pids=()
cleanup() {
	for p in "${pids[@]}"; do kill "$p" 2>/dev/null || true; done
	sleep 1
	rm -rf "$TMP"
}
trap cleanup EXIT

fail() {
	echo "FAIL: $*" >&2
	echo "== windows" >&2
	"$BIN" windows --list >&2 || true
	echo "== labwc log" >&2
	tail -40 "$OUT/labwc.log" >&2 || true
	exit 1
}

labwc -C "$CONF" -s "sleep 900" >"$OUT/labwc.log" 2>&1 &
pids+=($!)
for _ in $(seq 50); do
	s="$(find "$XDG_RUNTIME_DIR" -maxdepth 1 -name 'wayland-*' ! -name '*.lock' | head -1)"
	[ -n "$s" ] && break
	sleep 0.2
done
[ -n "${s:-}" ] || fail "labwc did not start"
export WAYLAND_DISPLAY="$(basename "$s")"
wlr-randr --output HEADLESS-1 --custom-mode 1280x720 2>/dev/null || true

# orOS (magenta, so its pixels are known) and a web page.
mkdir -p "$TMP/www"
printf '<!doctype html><title>orOS</title><body style="margin:0;background:#ff00ff">' >"$TMP/www/index.html"
printf '<!doctype html><title>Example page</title><body style="margin:0;background:#00ffff">' >"$TMP/www/page.html"
python3 -m http.server 47800 --bind 127.0.0.1 --directory "$TMP/www" >/dev/null 2>&1 &
pids+=($!)
sleep 1

SANDBOX=""
[ "$(id -u)" = 0 ] && SANDBOX=--no-sandbox
browser() {
	"$CHROME" --ozone-platform=wayland --user-data-dir="$TMP/profile" --no-first-run --no-default-browser-check \
		--disable-gpu --password-store=basic $SANDBOX "$@" >>"$OUT/chrome.log" 2>&1 &
	pids+=($!)
}

# wait_for PATTERN: until a line of "windows --list" matches (grep -E).
wait_for() {
	for _ in $(seq 100); do
		"$BIN" windows --list 2>/dev/null | grep -Eq "$1" && return 0
		sleep 0.3
	done
	fail "no window matching: $1"
}

# px NAME Y: grabs the screen (NAME.png, NAME.ppm) and prints the colour
# 20 px in from the left at height Y (left of a title bar's buttons and
# title); several Ys print several colours.
px() {
	local name="$1"
	shift
	grim "$OUT/$name.png" 2>/dev/null || true
	grim -t ppm "$OUT/$name.ppm"
	python3 - "$OUT/$name.ppm" "$@" <<'PY'
import sys
b = open(sys.argv[1], "rb").read()
parts, i = [], 0
while len(parts) < 4:
    while b[i:i+1].isspace(): i += 1
    if b[i:i+1] == b"#":
        while b[i:i+1] != b"\n": i += 1
        continue
    j = i
    while not b[j:j+1].isspace(): j += 1
    parts.append(b[i:j]); i = j
i += 1
w = int(parts[1])
print(" ".join("%02x%02x%02x" % tuple(b[i + (int(y) * w + 20) * 3:][:3]) for y in sys.argv[2:]))
PY
}
top() { px "$1" 4; }

# wait_paint NAME COLOUR: until the screen's middle (y=300) shows COLOUR.
wait_paint() {
	for _ in $(seq 40); do
		[ "$(px "$1" 300)" = "$2" ] && return 0
		sleep 0.5
	done
	echo "screen at y=0,4,20,40,60,300: $(px "$1" 0 4 20 40 60 300)"
	fail "the page never painted #$2"
}

browser --app=http://localhost:47800/
wait_for 'oros=true'
wait_paint oros ff00ff
echo "orOS alone, y=0,4,20,40,60: $(px oros 0 4 20 40 60)"
c="$(top oros)"
echo "orOS alone, top edge: #$c"
[ "$c" = "ff00ff" ] || fail "orOS's window has something over its top edge (#$c), a title bar?"

browser --new-window http://localhost:47800/page.html
wait_for $'\tExample page[^\t]*\tmax=.*oros=false'
wait_paint internet 00ffff
echo "Internet window, y=0,4,20,40,60: $(px internet 0 4 20 40 60)"
"$BIN" windows --list | tee "$OUT/list.txt"
c="$(top internet)"
echo "Internet window, top edge: #$c"
[ "$c" = "1f1d1a" ] || fail "the Internet window has no orOS title bar (top edge #$c)"

APP="$(awk -F'\t' 'index($2, "Example page") == 1 { print $1; exit }' "$OUT/list.txt")"
[ -n "$APP" ] || fail "no Internet window in the list"
"$BIN" windows --hide "$APP"
wait_for $'\tExample page[^\t]*\tmax=[a-z]+ min=true'
[ "$(top hidden)" = "ff00ff" ] || fail "orOS is not in front after the Internet window was minimized"
"$BIN" windows --show "$APP"
wait_for $'\tExample page[^\t]*\tmax=[a-z]+ min=false active=true'
[ "$(top shown)" = "1f1d1a" ] || fail "the Internet window did not come back in front"
"$BIN" windows --hide "$APP"
wait_for $'\tExample page[^\t]*\tmax=[a-z]+ min=true'

# Claude beside orOS, then minimized: orOS fills the screen again.
foot --app-id=claude --title=Claude sleep 900 >>"$OUT/foot.log" 2>&1 &
pids+=($!)
wait_for $'^claude\t'
sleep 1
"$BIN" windows --list | tee "$OUT/claude.txt"
grim "$OUT/claude.png" || true
"$BIN" windows --hide claude
wait_for $'^claude\t.*min=true'
"$BIN" windows --fill
wait_for 'max=true min=false active=[a-z]+ full=false oros=true'
"$BIN" windows --show claude
wait_for $'^claude\t.*min=false active=true'
grim "$OUT/claude-back.png" || true
echo "windows test passed"
