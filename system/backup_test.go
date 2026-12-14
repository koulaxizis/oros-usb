package main

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// K6: a home folder goes into parts on a disk and comes back through the
// staging folder; caches stay out, the files in use are only replaced at
// the next start (--apply), and files the backup lacks stay.
func TestBackupRoundTrip(t *testing.T) {
	old := backupPart
	backupPart = 1000 // several parts
	t.Cleanup(func() { backupPart = old })
	home, disk := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(home, "oros/data/desk.json"), `{"layouts":["gr:polytonic"]}`)
	writeFile(t, filepath.Join(home, "Documents/big.txt"), strings.Repeat("orOS ", 2000))
	writeFile(t, filepath.Join(home, ".cache/junk"), "cache")
	if err := os.Symlink("Documents/big.txt", filepath.Join(home, "link")); err != nil {
		t.Fatal(err)
	}
	out, err := makeBackup(home, disk, time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC), func(string, int) {})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(out) != "orOS-backup-2026-12-14-1605" {
		t.Fatal(out)
	}
	bi, err := readBackup(out)
	if err != nil || bi.Files != 2 || bi.Parts < 1 {
		t.Fatalf("%+v %v", bi, err)
	}
	if got := findBackups([]string{disk}); len(got) != 1 || got[0]["dir"] != out {
		t.Fatal(got)
	}

	// Put back on a "new stick": a home with other files.
	home2 := t.TempDir()
	writeFile(t, filepath.Join(home2, "oros/data/desk.json"), `{}`)
	writeFile(t, filepath.Join(home2, "mine.txt"), "stays")
	if err := unpackBackup(home2, out, func(string, int) {}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(home2, "oros/data/desk.json")); string(b) != `{}` {
		t.Fatal("restored over a file in use before the next start")
	}
	if err := applyRestore(home2); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(home2, "oros/data/desk.json")); !strings.Contains(string(b), "polytonic") {
		t.Fatalf("%s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(home2, "link")); len(b) != 10000 {
		t.Fatal("the link did not come back")
	}
	if _, err := os.Stat(filepath.Join(home2, ".cache/junk")); err == nil {
		t.Fatal("the cache was copied")
	}
	if _, err := os.Stat(filepath.Join(home2, "mine.txt")); err != nil {
		t.Fatal("a file the backup does not have was removed")
	}
	if _, err := os.Stat(filepath.Join(home2, restoreDir)); err == nil {
		t.Fatal("the staging folder stayed")
	}
	// Nothing staged: --apply does nothing.
	if err := applyRestore(home2); err != nil {
		t.Fatal(err)
	}
}

func TestBackupRefusesBadNamesAndHalfBackups(t *testing.T) {
	disk := t.TempDir()
	half := filepath.Join(disk, "orOS-backup-2026-12-14-1600")
	os.Mkdir(half, 0o700)
	writeFile(t, filepath.Join(half, "part-000"), "x")
	if _, err := readBackup(half); err == nil {
		t.Fatal("an unfinished backup was accepted")
	}
	if got := findBackups([]string{disk}); len(got) != 0 {
		t.Fatal(got)
	}
	// A backup whose tar names leave the folder writes nothing outside.
	evil := filepath.Join(disk, "orOS-backup-2026-12-14-1700")
	os.Mkdir(evil, 0o700)
	f, _ := os.Create(filepath.Join(evil, "part-000"))
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, n := range []string{"../escape.txt", "/abs.txt", "ok.txt"} {
		tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: 2, Typeflag: tar.TypeReg})
		tw.Write([]byte("hi"))
	}
	tw.Close()
	gz.Close()
	f.Close()
	writeFile(t, filepath.Join(evil, backupManifst), `{"user":"oros","parts":1,"bytes":6}`)
	home := filepath.Join(t.TempDir(), "home")
	os.Mkdir(home, 0o700)
	if err := unpackBackup(home, evil, func(string, int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(home), "escape.txt")); err == nil {
		t.Fatal("a name left the folder")
	}
	if _, err := os.Stat(filepath.Join(home, restoreDir, "ok.txt")); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"a/../b", "./a", "a//b", ""} {
		if _, ok := safeRel(n); ok {
			t.Error(n)
		}
	}
}

func TestBackupNeedsRoom(t *testing.T) {
	old := diskFree
	diskFree = func(string) (int64, error) { return 10, nil }
	t.Cleanup(func() { diskFree = old })
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "a.txt"), "data")
	if _, err := makeBackup(home, t.TempDir(), time.Now(), func(string, int) {}); err != errNoRoom {
		t.Fatal(err)
	}
}
