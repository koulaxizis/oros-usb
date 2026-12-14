package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestAutoDecision(t *testing.T) {
	off := false
	on := true
	cases := []struct {
		s                       sysUpdateSettings
		persistent, metered     bool
		current, staged, latest string
		want                    bool
		why                     string
	}{
		{sysUpdateSettings{}, true, false, "1", "", "2", true, ""},
		{sysUpdateSettings{Auto: &on}, true, false, "1", "", "2", true, ""},
		{sysUpdateSettings{Auto: &off}, true, false, "1", "", "2", false, "turned off by the owner"},
		{sysUpdateSettings{}, false, false, "1", "", "2", false, "no persistence partition"},
		{sysUpdateSettings{}, true, true, "1", "", "2", false, "metered network"},
		{sysUpdateSettings{}, true, false, "2", "", "2", false, "newest system already running"},
		{sysUpdateSettings{}, true, false, "1", "2", "2", false, "already downloaded for the next start"},
		// A newer release than the one staged goes ahead.
		{sysUpdateSettings{}, true, false, "1", "2", "3", true, ""},
	}
	for i, c := range cases {
		got, why := autoDecision(c.s, c.persistent, c.metered, c.current, c.staged, c.latest)
		if got != c.want || why != c.why {
			t.Fatalf("case %d: %v %q", i, got, why)
		}
	}
}

func TestMeteredValue(t *testing.T) {
	for out, want := range map[string]bool{"u 1\n": true, "u 3": true, "u 2": false, "u 4": false, "u 0": false, "": false, "s x": false} {
		if meteredValue(out) != want {
			t.Fatalf("%q", out)
		}
	}
}

func TestSysUpdateSettingsDefaultOn(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "sysupdate.json")
	if !readSysUpdateSettings(f).auto() {
		t.Fatal("missing file must mean on")
	}
	_ = os.WriteFile(f, []byte(`{"auto":false}`), 0o600)
	if readSysUpdateSettings(f).auto() {
		t.Fatal("off ignored")
	}
	_ = os.WriteFile(f, []byte(`not json`), 0o600)
	if !readSysUpdateSettings(f).auto() {
		t.Fatal("a broken file must mean on")
	}
}

func TestUpdateReady(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "p.json")
	write := func(p progress) {
		b, _ := json.Marshal(p)
		_ = os.WriteFile(f, b, 0o644)
	}
	if updateReady(f) != "" {
		t.Fatal("no file")
	}
	write(progress{Step: "download", Percent: 40, Auto: true})
	if updateReady(f) != "" {
		t.Fatal("still downloading")
	}
	write(progress{Step: "error", Done: true, Error: "x", Auto: true})
	if updateReady(f) != "" {
		t.Fatal("failed")
	}
	write(progress{Step: "done", Done: true, Version: "0.1.0-beta.14", Auto: true})
	if updateReady(f) != "0.1.0-beta.14" {
		t.Fatal("ready not reported")
	}
}

// The System button's update and the automatic one never run together,
// and the version that went into place is reported and remembered.
func TestUpdateLockAndStaged(t *testing.T) {
	old, oldSrc, oldLock, oldStaged := partitionUUID, mountSource, updateLockFile, stagedFile
	partitionUUID = func(string) (string, error) { return "u-1", nil }
	mountSource = func(string) string { return "/dev/sdb3" }
	dir := t.TempDir()
	updateLockFile = filepath.Join(dir, "lock")
	stagedFile = filepath.Join(dir, "staged")
	defer func() { partitionUUID, mountSource, updateLockFile, stagedFile = old, oldSrc, oldLock, oldStaged }()
	src, target := t.TempDir(), t.TempDir()
	writeRelease(t, src, "2026.12.14", false)
	o := updateOpts{source: src, target: target, cmdline: "boot=live components persistence"}

	lf, err := os.OpenFile(updateLockFile, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if _, err := updateVersion(o, func(string, int) {}); !errors.Is(err, errUpdateBusy) {
		t.Fatalf("second update while one runs: %v", err)
	}
	lf.Close()

	v, err := updateVersion(o, func(string, int) {})
	if err != nil || v != "2026.12.14" {
		t.Fatalf("update: %q %v", v, err)
	}
	markStaged(v)
	if stagedVersion() != "2026.12.14" {
		t.Fatal("staged version not kept")
	}
	if ok, _ := autoDecision(sysUpdateSettings{}, true, false, "2026.12.01", stagedVersion(), "2026.12.14"); ok {
		t.Fatal("the same version would be downloaded again")
	}
}
