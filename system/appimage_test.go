package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeAppImage is /bin/true with the AppImage mark in the ELF header's
// padding (bytes 8-10), so it runs and counts as an AppImage.
func fakeAppImage(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	b, err := os.ReadFile("/bin/true")
	if err != nil {
		t.Skip("no /bin/true")
	}
	copy(b[8:], []byte{'A', 'I', 2})
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, b, mode))
	must(t, os.Chmod(path, mode))
}

// A downloaded AppImage (saved without the execute bit) opens with a
// click; only AppImages that appimage.list offered run.
func TestDownloadedAppImageOpens(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	must(t, os.MkdirAll(filepath.Join(home, "oros", "data"), 0o700))
	oldW, oldS := appImageWait, appImageSelf
	defer func() { appImageWait, appImageSelf = oldW, oldS }()
	appImageWait, appImageSelf = 3*time.Second, func() string { return "/bin/true" }

	dl := filepath.Join(filesHome(home), "Downloads")
	app := filepath.Join(dl, "NULL-JSFX-Hub-Linux.AppImage")
	fakeAppImage(t, app, 0o664)
	must(t, os.WriteFile(filepath.Join(dl, "notes.txt"), []byte("x"), 0o644))
	must(t, os.WriteFile(filepath.Join(dl, "fake.AppImage"), []byte("#!/bin/sh\necho hi\n"), 0o755))

	l := appImageList()
	files, _ := l["files"].([]map[string]any)
	if len(files) != 2 {
		t.Fatalf("list: %v", l)
	}
	if r := appImageOpen(app, "el"); r["ok"] != true {
		t.Fatalf("open: %v", r)
	}
	info, err := os.Stat(app)
	must(t, err)
	if info.Mode().Perm() != 0o764 {
		t.Fatalf("mode %v: only the owner's execute bit is added", info.Mode().Perm())
	}
	if r := appImageOpen(filepath.Join(dl, "fake.AppImage"), ""); r["ok"] != false || r["error"] != "not an AppImage" {
		t.Fatalf("a script named .AppImage: %v", r)
	}
	for _, p := range []string{"/bin/true", dl + "/../Downloads/NULL-JSFX-Hub-Linux.AppImage", filepath.Join(dl, "notes.txt")} {
		if r := appImageOpen(p, ""); r["ok"] != false {
			t.Fatalf("%s should not run: %v", p, r)
		}
	}
}
