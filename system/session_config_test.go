package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The orOS session starts without ambient capabilities: pam_systemd
// (systemd 257) adds CAP_WAKE_ALARM and bubblewrap then refuses every
// Flatpak program (beta.14 live test).
func TestSessionStartsWithoutAmbientCapabilities(t *testing.T) {
	b, err := os.ReadFile("../config/includes.chroot/etc/systemd/system/oros-session.service")
	must(t, err)
	if !strings.Contains(string(b), "\nExecStart=/usr/bin/setpriv --ambient-caps -all /usr/local/bin/oros-session\n") {
		t.Fatal("oros-session.service does not drop the ambient capabilities")
	}
}

// Chromium's wrapper sources /etc/chromium.d/zz-oros: Debian's
// --disable-background-networking (it stops forced add-ons from
// installing) goes, and every --disable-features list becomes one, since
// Chromium reads only the last.
func TestChromiumFlagsLetForcedAddOnsInstall(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	script := `CHROMIUM_FLAGS="--disk-cache-dir=/x --load-extension= --disable-background-networking --disable-features=MediaRouter,OptimizationHints"
set -- --ozone-platform=wayland "--app=a b" --disable-features=Translate --load-extension=/e1,/e2
. ../config/includes.chroot/etc/chromium.d/zz-oros
printf '%s\n' "$CHROMIUM_FLAGS" "$@"`
	out, err := exec.Command(sh, "-c", script).CombinedOutput()
	must(t, err)
	got := strings.Split(strings.TrimSpace(string(out)), "\n")
	want := []string{
		"--disk-cache-dir=/x --disable-features=MediaRouter,OptimizationHints,Translate",
		"--ozone-platform=wayland", "--app=a b", "--load-extension=/e1,/e2",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}
