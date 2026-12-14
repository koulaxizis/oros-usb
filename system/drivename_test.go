package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDriveDeviceName(t *testing.T) {
	oldUUID, oldCmd, oldDMI := dataPartitionUUID, cmdlineFile, dmiDir
	defer func() { dataPartitionUUID, cmdlineFile, dmiDir = oldUUID, oldCmd, oldDMI }()
	dir := t.TempDir()
	cmdlineFile = filepath.Join(dir, "cmdline")
	dmiDir = dir
	os.WriteFile(cmdlineFile, []byte("boot=live persistence persistence-label=persistence"), 0o644)
	dataPartitionUUID = func() string { return "" }
	if n := driveDeviceName(); n != "" {
		t.Fatalf("no data partition: %q", n)
	}
	dataPartitionUUID = func() string { return "3F2A91C0-7D44-4B1E-9C55-0123456789AB" }
	if n := driveDeviceName(); n != "orOS USB 3f2a" {
		t.Fatal(n)
	}
	os.WriteFile(cmdlineFile, []byte("boot=live persistence persistence-label=orosdisk"), 0o644)
	for vendor, want := range map[string]string{
		"LENOVO\n":                           "orOS Lenovo 3f2a",
		"Dell Inc.":                          "orOS Dell 3f2a",
		"HP":                                 "orOS HP 3f2a",
		"ASUSTeK COMPUTER INC.":              "orOS ASUSTeK 3f2a",
		"To Be Filled By O.E.M.":             "orOS PC 3f2a",
		"System manufacturer":                "orOS PC 3f2a",
		"Micro-Star International Co., Ltd.": "orOS Micro-Star 3f2a",
	} {
		os.WriteFile(filepath.Join(dir, "sys_vendor"), []byte(vendor), 0o644)
		if n := driveDeviceName(); n != want {
			t.Errorf("%q: %q, want %q", vendor, n, want)
		}
	}
	if s := shortID("ab-cd-ef"); s != "abcd" {
		t.Fatal(s)
	}
	if s := shortID("x"); s != "" {
		t.Fatal(s)
	}
}

// An installed disk is another device: its own name, its folders move
// to that name, the stick's sync state goes (a fresh state only adds),
// everything else stays.
func TestDriveFreshCopy(t *testing.T) {
	home := t.TempDir()
	p := driveSettings(home)
	os.MkdirAll(filepath.Join(filepath.Dir(p), "state"), 0o700)
	os.WriteFile(filepath.Join(filepath.Dir(p), "state", "f1.json"), []byte("{}"), 0o600)
	os.MkdirAll(filepath.Join(filepath.Dir(p), "cache", "outbox"), 0o700)
	os.WriteFile(filepath.Join(filepath.Dir(p), "cache", "outbox", "x"), []byte("waiting"), 0o600)
	os.WriteFile(p, []byte(`{"device":"orOS USB 3f2a","folders":[
	 {"id":"f1","local":"/home/oros/Music","remote":"/internal/Drive/orOS USB 3f2a/Music"},
	 {"id":"f2","local":"/home/oros/Other","remote":"/internal/Shared/Other"}],
	 "mount":"/home/oros/orOS","lang":"el"}`), 0o600)
	if err := driveFreshCopy(home, "orOS Lenovo 9b1c"); err != nil {
		t.Fatal(err)
	}
	var s struct {
		Device  string `json:"device"`
		Mount   string `json:"mount"`
		Lang    string `json:"lang"`
		Folders []struct{ ID, Local, Remote string }
	}
	b, _ := os.ReadFile(p)
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Device != "orOS Lenovo 9b1c" || s.Mount != "/home/oros/orOS" || s.Lang != "el" || len(s.Folders) != 2 {
		t.Fatalf("%s", b)
	}
	if s.Folders[0].Remote != "/internal/Drive/orOS Lenovo 9b1c/Music" || s.Folders[1].Remote != "/internal/Shared/Other" {
		t.Fatalf("%+v", s.Folders)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "state")); !os.IsNotExist(err) {
		t.Fatal("sync state kept")
	}
	if b, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "cache", "outbox", "x")); string(b) != "waiting" {
		t.Fatal("a file waiting to go up was lost")
	}
	if driveSavedName(home) != "orOS Lenovo 9b1c" {
		t.Fatal(driveSavedName(home))
	}
	// No orOS Drive in the copied home: nothing to do.
	if err := driveFreshCopy(t.TempDir(), "x"); err != nil {
		t.Fatal(err)
	}
}
