#!/usr/bin/env bash
# WIN-1: open windows over orOS on a real labwc (headless, no VM), with
# the image's labwc settings (config/.../oros-labwc) and a real Chrome:
#  - orOS's window (an --app window on localhost:47800) has no title bar,
#    the Internet window (a normal browser window) has labwc's, with
#    Minimize (checked on the screen's pixels: the theme's title colour);
#  - "oros-system windows" lists both, minimizes the Internet window and
#    brings it back;
#  - a Claude window (foot with the app id "claude") is minimized and
#    brought back; orOS keeps (or gets back) the whole screen;
#  - the title bar's buttons work with a real click (BTN-1, Chris
#    2026-12-22: Proton Mail Bridge's Minimize, Maximize and Close did
#    nothing, because rc.xml's own <mouse> section had replaced all of
#    labwc's default mouse bindings): Minimize on the Internet window,
#    Maximize and Close on a program's window (foot).
#   scripts/test-windows.sh <oros-system binary> [out dir]
# Needs labwc, grim, foot, wlrctl, python3 and google-chrome (or CHROME=...).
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
"$BIN" windows --hide claude
wait_for $'^claude\t.*min=true'

# Real clicks on the title bar's buttons (BTN-1). wlrctl moves a virtual
# pointer; a big move left and up puts it in the top left corner first.
# Where the buttons are is read off the screen: the three icons (layout
# iconify,max,close; the theme's #e8e4dc) at the right of the top 30
# rows of a maximized window, so a labwc that sizes buttons another way
# is still hit.
click() {
	wlrctl pointer move -5000 -5000
	sleep 0.2
	wlrctl pointer move "$1" "$2"
	sleep 0.2
	wlrctl pointer click left
	sleep 0.5
}
# buttons NAME: prints the x of the middle of Minimize, Maximize and
# Close, then the y of their middle.
# The pointer goes to the top left corner first: a button under it is
# drawn in the hover colour.
buttons() {
	wlrctl pointer move -5000 -5000
	sleep 0.5
	grim -t ppm "$OUT/$1.ppm"
	python3 - "$OUT/$1.ppm" <<'PY'
import re, sys
b = open(sys.argv[1], "rb").read()
m = re.match(rb"P6\s+(\d+)\s+(\d+)\s+\d+\s", b)
w, d = int(m[1]), b[m.end():]
xs, ys = set(), []
for y in range(30):
    for x in range(w - 200, w):
        if d[(y * w + x) * 3:][:3] == b"\xe8\xe4\xdc":
            xs.add(x)
            ys.append(y)
groups = []
for x in sorted(xs):
    if groups and x - groups[-1][-1] <= 8:
        groups[-1].append(x)
    else:
        groups.append([x])
if len(groups) < 3:
    sys.exit("title bar buttons not found: %r" % groups)
print(" ".join(str((g[0] + g[-1]) // 2) for g in groups[-3:]), (min(ys) + max(ys)) // 2)
PY
}

"$BIN" windows --show "$APP"
wait_for $'\tExample page[^\t]*\tmax=true min=false active=true'
sleep 1
read -r MIN MAX CLOSE BY < <(buttons internet-buttons) || fail "no title bar buttons on the Internet window"
echo "title bar buttons at x $MIN $MAX $CLOSE, y $BY"
click "$MIN" "$BY"
wait_for $'\tExample page[^\t]*\tmax=[a-z]+ min=true'
echo "Minimize on the Internet window's title bar works"

foot --app-id=program --title=Program sleep 900 >>"$OUT/foot.log" 2>&1 &
pids+=($!)
wait_for $'^program\t.*max=true min=false active=true'
sleep 1
read -r MIN MAX CLOSE BY < <(buttons program-buttons) || fail "no title bar buttons on the program's window"
click "$MAX" "$BY"
wait_for $'^program\t.*max=false'
echo "Maximize on a program's title bar works (it is no longer maximized)"
wlrctl toplevel maximize app_id:program
wait_for $'^program\t.*max=true'
sleep 1
click "$CLOSE" "$BY"
for _ in $(seq 30); do
	"$BIN" windows --list 2>/dev/null | grep -q $'^program\t' || break
	sleep 0.3
done
"$BIN" windows --list 2>/dev/null | grep -q $'^program\t' && fail "Close on a program's title bar did not close it"
echo "Close on a program's title bar works"
echo "windows test passed"
