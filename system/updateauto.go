package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Automatic system updates (orOS USB gap list item 1, Chris 2026-12-14).
// The release workflow publishes a new system as soon as Debian fixes a
// security hole in Chromium or the kernel (.github/workflows/security.yml),
// not only on the 1st of the month. oros-update-auto.timer runs
// "oros-system update --auto" as root 10 minutes after the start and
// every 6 hours; it downloads that system into the free slot exactly as
// System › System update does (same release, same checks), and the System
// extension tells the person it is ready for the next start. It does
// nothing when the owner turned it off (System › System update, kept in
// the owner's ~/oros/data/sysupdate.json), without a persistence
// partition, on a metered network (a phone's hotspot), or when that
// version is already in place.

var (
	// ownerUpdateSettings is the owner's choice; the first user of the
	// stick is the owner and keeps /home/oros (users.go).
	ownerUpdateSettings = "/home/oros/oros/data/sysupdate.json"
	// stagedFile names the version the last update put in place. It lives
	// on the persistence partition, so a person who starts the previous
	// system from the menu is not sent the same download again.
	stagedFile = "/home/.oros-update-staged"
)

type sysUpdateSettings struct {
	// Auto is on unless the owner turned it off.
	Auto *bool `json:"auto,omitempty"`
}

func readSysUpdateSettings(file string) sysUpdateSettings {
	var s sysUpdateSettings
	if b, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func (s sysUpdateSettings) auto() bool { return s.Auto == nil || *s.Auto }

func markStaged(version string) {
	if version == "" {
		return
	}
	_ = os.WriteFile(stagedFile+".tmp", []byte(version+"\n"), 0o644)
	_ = os.Rename(stagedFile+".tmp", stagedFile)
}

func stagedVersion() string {
	b, _ := os.ReadFile(stagedFile)
	return strings.TrimSpace(string(b))
}

// networkMetered asks NetworkManager whether the connection costs money
// by the megabyte: set by the person, or guessed (a phone's hotspot).
var networkMetered = func() bool {
	out, err := run("busctl", "get-property", "org.freedesktop.NetworkManager", "/org/freedesktop/NetworkManager",
		"org.freedesktop.NetworkManager", "Metered")
	if err != nil {
		return false
	}
	return meteredValue(out)
}

// meteredValue reads busctl's answer: NM_METERED_YES (1) and
// NM_METERED_GUESS_YES (3) count as metered.
func meteredValue(out string) bool {
	f := strings.Fields(out)
	if len(f) != 2 || f[0] != "u" {
		return false
	}
	n, err := strconv.Atoi(f[1])
	return err == nil && (n == 1 || n == 3)
}

// autoDecision says whether the automatic update downloads latest; why
// not, when it does not.
func autoDecision(s sysUpdateSettings, persistent, metered bool, current, staged, latest string) (bool, string) {
	switch {
	case !s.auto():
		return false, "turned off by the owner"
	case !persistent:
		return false, "no persistence partition"
	case metered:
		return false, "metered network"
	case latest == "" || latest == current:
		return false, "newest system already running"
	case latest == staged:
		return false, "already downloaded for the next start"
	}
	return true, ""
}

// autoSource is where the automatic update reads the release; tests
// point it at a folder.
var autoSource = updateURL

func autoUpdateMain() int {
	if os.Geteuid() != 0 && os.Getenv("OROS_TEST_AUTO") == "" {
		fmt.Fprintln(os.Stderr, "update --auto runs as root (oros-update-auto.service)")
		return 2
	}
	s := readSysUpdateSettings(ownerUpdateSettings)
	persistent := persistenceTarget() != ""
	// Cheap checks first: nothing is fetched when it is off.
	if ok, why := autoDecision(s, persistent, false, "", "", "?"); !ok {
		fmt.Println("automatic update:", why)
		return 0
	}
	if networkMetered() {
		fmt.Println("automatic update: metered network")
		return 0
	}
	m, err := fetchManifest(autoSource)
	if errors.Is(err, errNoRelease) {
		fmt.Println("automatic update: no release")
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "automatic update:", err)
		return 1
	}
	if ok, why := autoDecision(s, persistent, false, currentVersion(), stagedVersion(), m.Version); !ok {
		fmt.Println("automatic update:", why)
		return 0
	}
	fmt.Println("automatic update: downloading", m.Version)
	report := progressWriter(updateProgressFile)
	v, err := updateVersion(updateOpts{source: autoSource}, func(step string, pct int) {
		report(progress{Step: step, Percent: pct, Auto: true})
	})
	if errors.Is(err, errUpdateBusy) {
		fmt.Println("automatic update: another update is running")
		return 0
	}
	if err != nil {
		report(progress{Step: "error", Done: true, Error: err.Error(), Auto: true})
		fmt.Fprintln(os.Stderr, "automatic update:", err)
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true, Version: v, Auto: true})
	markStaged(v)
	return 0
}

// updateReady is the version waiting for the next start, for the status
// answer: the System extension shows it once (with Restart now).
func updateReady(progressFile string) string {
	b, err := os.ReadFile(progressFile)
	if err != nil {
		return ""
	}
	var p progress
	if json.Unmarshal(b, &p) != nil || !p.Done || p.Error != "" || p.Version == "" || p.Version == currentVersion() {
		return ""
	}
	return p.Version
}

// sysUpdateGet and sysUpdateSet are the System panel's switch (owner
// only): the file is the owner's own, so no root is needed.
func sysUpdateGet() reply {
	return reply{"ok": true, "auto": readSysUpdateSettings(ownerSettingsPath()).auto()}
}

func sysUpdateSet(on bool) reply {
	if !ownerOnly() {
		return reply{"ok": false, "error": "owner only"}
	}
	file := ownerSettingsPath()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return fail(err, "")
	}
	b, _ := json.Marshal(sysUpdateSettings{Auto: &on})
	if err := os.WriteFile(file+".tmp", b, 0o600); err != nil {
		return fail(err, "")
	}
	if err := os.Rename(file+".tmp", file); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true, "auto": on}
}

// ownerSettingsPath is sysupdate.json in the running user's own data
// folder: the owner runs as /home/oros, so it is ownerUpdateSettings there.
func ownerSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ownerUpdateSettings
	}
	return filepath.Join(home, "oros", "data", "sysupdate.json")
}
