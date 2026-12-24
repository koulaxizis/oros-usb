#!/bin/sh
# Runs oros-session's watchdog with a fake labwc, without a VM: a window
# that never pings is restarted, the second time with the GPU off, and a
# window that pings is left alone.
#   scripts/test-session-watchdog.sh
set -eu
SESSION="$(cd "$(dirname "$0")/.." && pwd)/config/includes.chroot/usr/local/bin/oros-session"
T="$(mktemp -d)"
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin"
# The fake labwc pings like the System extension, in mode "gpu" only once
# Chromium runs with the GPU off.
cat > "$T/bin/labwc" <<'FAKE'
#!/bin/sh
# A stand-in for the orOS browser, which the watchdog looks for by its
# profile (in mode "closed" it ends after a few seconds, as Chromium does
# when it closes normally, and comes back when the window is asked for).
browser() { sh -c 'sleep "$1"' sh "$1" "--user-data-dir=$HOME/oros/data/profile" & }
if [ "$MODE" = closed ]; then
	browser 6
	for _ in 1 2 3; do date +%s%N > "$OROS_ALIVE"; sleep 2; done
	until [ -f "$OROS_RELOAD" ]; do sleep 1; done
	rm -f "$OROS_RELOAD"
	echo reloaded >> "$HOME/fake-labwc.log"
	browser 1000
	while :; do date +%s%N > "$OROS_ALIVE"; sleep 2; done
fi
browser 1000
if [ "$MODE" = gpu ]; then
	case "$OROS_PORTABLE_BROWSER_ARGS" in *--disable-gpu*) ;; *) exec sleep 1000 ;; esac
fi
# In mode "crash" it pings three times and stops, like a page that
# crashed; when the watchdog asks for the orOS window again (OROS_RELOAD,
# as oros-kiosk does) it pings again.
if [ "$MODE" = crash ]; then
	for _ in 1 2 3; do date +%s%N > "$OROS_ALIVE"; sleep 2; done
	until [ -f "$OROS_RELOAD" ]; do sleep 1; done
	rm -f "$OROS_RELOAD"
	echo reloaded >> "$HOME/fake-labwc.log"
	browser 1000
fi
while :; do date +%s%N > "$OROS_ALIVE"; sleep 2; done
FAKE
chmod +x "$T/bin/labwc"

run() {
	rm -rf "$T/home"
	mkdir -p "$T/home"
	HOME="$T/home" XDG_RUNTIME_DIR="$T" PATH="$T/bin:$PATH" MODE="$1" OROS_WATCHDOG_HEALTHY="${OROS_WATCHDOG_HEALTHY:-1800}" \
		OROS_WATCHDOG_FIRST=10 OROS_WATCHDOG_QUIET=10 timeout "$2" sh "$SESSION" || true
	cat "$T/home/oros/data/session.log"
}

FAIL=0
LOG="$(run gpu 45)"
echo "$LOG"
for want in "restart 1 of 3 as before" "restart 2 of 3 with the GPU off" "start (GPU off)" "watchdog: orOS is showing"; do
	echo "$LOG" | grep -qF "$want" || { echo "FAIL: no \"$want\"" >&2; FAIL=1; }
done
echo "$LOG" | grep -q "restart 3" && { echo "FAIL: restarted after orOS showed" >&2; FAIL=1; }
LOG="$(run ok 25)"
echo "$LOG"
echo "$LOG" | grep -q "orOS is showing" || { echo "FAIL: ping not seen" >&2; FAIL=1; }
echo "$LOG" | grep -q "no sign of life" && { echo "FAIL: a pinging window was restarted" >&2; FAIL=1; }
# A page that showed and went silent: only the orOS window starts again
# (RELOAD-1), labwc and its programs stay.
LOG="$(run crash 50)"
echo "$LOG"
echo "$LOG" | grep -qF "orOS window only, 1 of 3" || { echo "FAIL: no orOS-window-only restart" >&2; FAIL=1; }
echo "$LOG" | grep -q "restart 1 of" && { echo "FAIL: the whole session restarted after a crash" >&2; FAIL=1; }
# The browser closed by itself (a normal Chromium exit): its window comes
# back at once, without counting as a restart (H, laptop 2026-12-22).
LOG="$(run closed 35)"
echo "$LOG"
echo "$LOG" | grep -qF "the orOS browser closed, orOS window again" || { echo "FAIL: a closed browser did not come back" >&2; FAIL=1; }
echo "$LOG" | grep -q "no sign of life" && { echo "FAIL: a closed browser waited for the silence limit" >&2; FAIL=1; }
# Healthy long enough, the counts start over (WATCH-RESET).
LOG="$(OROS_WATCHDOG_HEALTHY=10 run crash 60)"
echo "$LOG"
echo "$LOG" | grep -qF "restart counts start over" || { echo "FAIL: counts never started over" >&2; FAIL=1; }
[ "$FAIL" = 0 ] && echo "PASS: session watchdog"
exit "$FAIL"
