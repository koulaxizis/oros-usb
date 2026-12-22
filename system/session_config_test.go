package main

import (
	"os"
	"os/exec"
	"path/filepath"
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

// The image's spell-check dictionaries land in the profile that starts
// (its --user-data-dir), and one the profile has already stays as it is.
func TestDictionariesGoIntoTheProfile(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	dir := t.TempDir()
	dicts, prof := filepath.Join(dir, "dicts"), filepath.Join(dir, "my profile")
	must(t, os.MkdirAll(dicts, 0o755))
	must(t, os.MkdirAll(filepath.Join(prof, "Dictionaries"), 0o755))
	must(t, os.WriteFile(filepath.Join(dicts, "el-GR-3-0.bdic"), []byte("BDic el"), 0o644))
	must(t, os.WriteFile(filepath.Join(dicts, "en-US-10-2.bdic"), []byte("BDic en"), 0o644))
	must(t, os.WriteFile(filepath.Join(prof, "Dictionaries", "en-US-10-2.bdic"), []byte("mine"), 0o644))
	script := `set -- --app=x "--user-data-dir=` + prof + `"
. ../config/includes.chroot/etc/chromium.d/zz-oros
printf '%s\n' "$@"`
	cmd := exec.Command(sh, "-c", script)
	cmd.Env = append(os.Environ(), "OROS_DICTS="+dicts, "HOME="+dir)
	out, err := cmd.CombinedOutput()
	must(t, err)
	if got := strings.TrimSpace(string(out)); got != "--app=x\n--user-data-dir="+prof {
		t.Fatalf("arguments changed: %q", got)
	}
	if b, _ := os.ReadFile(filepath.Join(prof, "Dictionaries", "el-GR-3-0.bdic")); string(b) != "BDic el" {
		t.Fatalf("el: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(prof, "Dictionaries", "en-US-10-2.bdic")); string(b) != "mine" {
		t.Fatalf("en replaced: %q", b)
	}
}
