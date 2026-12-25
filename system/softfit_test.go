package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFlatpakSizes(t *testing.T) {
	for in, want := range map[string]int64{"1.2 GB": 1200, "400.1 MB": 401, "512 bytes": 1, "3.0 kB": 1, "2 GB": 2000, "0 bytes": 0} {
		if got, ok := flatpakSizeMB(in); !ok || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, ok, want)
		}
	}
	if _, ok := flatpakSizeMB("lots"); ok {
		t.Error("read a size from nothing")
	}
	out := "        ID: org.qgis.qgis\n       Ref: app/org.qgis.qgis/x86_64/stable\n  Download: 400.1 MB\n Installed: 1.2 GB\n   Runtime: org.kde.Platform/x86_64/6.8\n       Sdk: org.kde.Sdk/x86_64/6.8\n"
	fi, ok := parseRemoteInfo(out)
	if !ok || fi.InstalledMB != 1200 || fi.Runtime != "org.kde.Platform/x86_64/6.8" {
		t.Fatalf("remote-info: %+v %v", fi, ok)
	}
}

// SIZE-1: the size before an install counts the runtime a program brings
// when it is not here yet, and an install that would fill the disk is
// refused with the numbers; offline the catalog's size stays the check.
func TestInstallCountsTheRuntimeAndKeepsRoom(t *testing.T) {
	oldInfo, oldHas := flatpakRemoteInfo, flatpakHas
	t.Cleanup(func() { flatpakRemoteInfo, flatpakHas = oldInfo, oldHas })
	sizes := map[string]flatpakInfo{
		"org.qgis.qgis//stable":               {InstalledMB: 1200, Runtime: "org.kde.Platform/x86_64/6.8"},
		"runtime/org.kde.Platform/x86_64/6.8": {InstalledMB: 1200},
		"org.huge.App":                        {InstalledMB: 1 << 40},
	}
	flatpakRemoteInfo = func(ref string) (flatpakInfo, error) {
		if fi, ok := sizes[ref]; ok {
			return fi, nil
		}
		return flatpakInfo{}, errors.New("offline")
	}
	have := false
	flatpakHas = func(string) bool { return have }
	need, err := flatpakNeedMB("org.qgis.qgis//stable")
	if err != nil || need != 2800 {
		t.Fatalf("with its runtime: %d %v, want 2800", need, err)
	}
	have = true
	if need, _ := flatpakNeedMB("org.qgis.qgis//stable"); need != 1400 {
		t.Fatalf("runtime already here: %d, want 1400", need)
	}
	home := t.TempDir()
	if _, err := softFits(home, "org.qgis.qgis//stable"); err != nil {
		t.Fatalf("a small program refused: %v", err)
	}
	_, err = softFits(home, "org.huge.App")
	var ns errNoSpace
	if !errors.As(err, &ns) || ns.need <= 1<<40 || ns.free <= 0 {
		t.Fatalf("a program bigger than the disk: %v", err)
	}
	if _, err := softFits(home, "org.unknown.App"); err != nil {
		t.Fatalf("offline should leave it to the catalog's size: %v", err)
	}
	if r := softReserveMB(home); r < 1024 || r > 4096 {
		t.Fatalf("reserve %d", r)
	}
}

// QGIS has two branches on Flathub, and flatpak refused to choose one
// ("Similar refs found for org.qgis.qgis in flathub"): the catalog names
// the branch and the install asks for it.
func TestQGISInstallsItsBranch(t *testing.T) {
	c := repoCatalog(t)
	q, ok := c.item("qgis", "tool")
	if !ok || q.Install.Linux.Branch == "" {
		t.Fatal("QGIS names no branch")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "args.txt")
	bin := filepath.Join(dir, "flatpak")
	must(t, os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >> "+log+"\n"), 0o755))
	filter := filepath.Join(dir, "flathub.filter")
	must(t, os.WriteFile(filter, []byte("deny app/*\n"), 0o644))
	oldBin, oldCheck, oldInfo := flatpakBin, flathubCheck, flatpakRemoteInfo
	flatpakBin, flathubCheck = bin, filter
	flatpakRemoteInfo = func(string) (flatpakInfo, error) { return flatpakInfo{}, errors.New("offline") }
	t.Cleanup(func() { flatpakBin, flathubCheck, flatpakRemoteInfo = oldBin, oldCheck, oldInfo })
	if err := toolRun(t.TempDir(), "install", q, func(string, int) {}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	if !strings.Contains(string(b), "install --noninteractive -y flathub org.qgis.qgis//"+q.Install.Linux.Branch) {
		t.Fatalf("flatpak was not asked for the branch:\n%s", b)
	}
	for _, bad := range []string{`"branch":"a b"`, `"branch":"../x"`, `"branch":"-x"`} {
		js := `{"version":1,"items":[{"id":"qq","kind":"tool","extra":true,"category":"tools","licence":"x","name":{"en":"x"},"install":{"linux":{"via":"flatpak","ref":"org.qgis.qgis",` + bad + `}}}]}`
		if _, err := parseCatalog([]byte(js)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

// EN-ONLY: the programs without Greek menus say so in the catalog, and the
// catalog refuses a language that is not a plain code.
func TestEnglishOnlyProgramsAreMarked(t *testing.T) {
	c := repoCatalog(t)
	for _, id := range []string{"darktable", "fontforge", "displaycal", "kiwix-desktop", "vscodium"} {
		it, ok := c.item(id, "tool")
		if !ok || len(it.Langs) == 0 || strings.Contains(strings.Join(it.Langs, ","), "el") {
			t.Errorf("%s: not marked English only (%v)", id, it.Langs)
		}
	}
	js := `{"version":1,"items":[{"id":"ai","kind":"builtin","category":"ai","name":{"en":"x"},"langs":["<b>"]}]}`
	if _, err := parseCatalog([]byte(js)); err == nil {
		t.Error("accepted a bad language")
	}
}

// PrusaSlicer gets its certificate store, DisplayCAL starts without asking
// the internet for updates (only when it has no settings yet), Kiwix
// Desktop reaches the library folder.
func TestProgramsGetTheirFixes(t *testing.T) {
	home := t.TempDir()
	dir := t.TempDir()
	log := filepath.Join(dir, "args.txt")
	bin := filepath.Join(dir, "flatpak")
	must(t, os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >> "+log+"\n"), 0o755))
	oldBin := flatpakBin
	flatpakBin = bin
	t.Cleanup(func() { flatpakBin = oldBin })
	programSetup(home, map[string]string{"com.prusa3d.PrusaSlicer": "2.9", "net.displaycal.DisplayCAL": "3.9", "org.kiwix.desktop": "2.4", "org.other.App": ""})
	b, _ := os.ReadFile(log)
	for _, want := range []string{
		"--user override --env=SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt com.prusa3d.PrusaSlicer",
		"--user override --filesystem=~/.local/share/oros-library:create org.kiwix.desktop",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %q in:\n%s", want, b)
		}
	}
	if strings.Contains(string(b), "org.other.App") {
		t.Error("a program without fixes was changed")
	}
	ini := filepath.Join(home, ".var", "app", "net.displaycal.DisplayCAL", "config", "DisplayCAL", "DisplayCAL.ini")
	got, err := os.ReadFile(ini)
	if err != nil || !strings.Contains(string(got), "update_check = 0") {
		t.Fatalf("DisplayCAL settings: %q %v", got, err)
	}
	must(t, os.WriteFile(ini, []byte("[Default]\nupdate_check = 1\n"), 0o600))
	programSetup(home, map[string]string{"net.displaycal.DisplayCAL": "3.9"})
	if got, _ := os.ReadFile(ini); !strings.Contains(string(got), "update_check = 1") {
		t.Fatal("the person's own setting was overwritten")
	}
	libraryEnsure(home)
	if st, err := os.Stat(filepath.Join(home, ".local", "share", "oros-library", "kiwix")); err != nil || !st.IsDir() {
		t.Fatalf("library folder: %v", err)
	}
}
