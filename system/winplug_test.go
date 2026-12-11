package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWinplugCandidatesOnlyPluginFiles(t *testing.T) {
	home := t.TempDir()
	dl := filepath.Join(filesHome(home), "Downloads")
	_ = os.MkdirAll(filepath.Join(dl, "Synth.vst3", "Contents"), 0o755)
	_ = os.MkdirAll(filepath.Join(dl, "folder.exe"), 0o755) // a folder named .exe is not an installer
	now := time.Now()
	for i, n := range []string{"setup.exe", "Plug.MSI", "pack.zip", "fx.clap", "old.dll", "notes.txt", ".hidden.exe", "song.wav"} {
		p := filepath.Join(dl, n)
		_ = os.WriteFile(p, []byte("x"), 0o644)
		_ = os.Chtimes(p, now, now.Add(time.Duration(i)*time.Minute))
	}
	got := winplugCandidates(home)
	var names []string
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	want := "old.dll fx.clap pack.zip Plug.MSI setup.exe Synth.vst3"
	if strings.Join(names, " ") != want {
		t.Fatalf("got %q, want %q (newest first)", strings.Join(names, " "), want)
	}
}

func TestWinplugAddTakesOnlyOfferedFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// set up as if installed
	dir := winplugDir(home)
	_ = os.MkdirAll(filepath.Dir(winplugLoader(home)), 0o755)
	_ = os.WriteFile(winplugLoader(home), []byte("#!/bin/sh\n"), 0o755)
	_ = os.MkdirAll(yabridgeDir(home), 0o755)
	_ = os.WriteFile(filepath.Join(yabridgeDir(home), "yabridgectl"), []byte("#!/bin/sh\n"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"wine":"w","yabridge":"y"}`), 0o644)
	if _, ok := winplugInstalled(home); !ok {
		t.Fatal("should count as set up")
	}
	for _, p := range []string{"/etc/passwd", filepath.Join(home, "x.exe"), filepath.Join(filesHome(home), "Downloads", "..", "x.exe")} {
		if r := winplugAdd(p); r["ok"] != false || r["error"] != "not a file from Downloads" {
			t.Fatalf("%s: %v", p, r)
		}
	}
}

func TestWinplugNotInstalledWithoutFiles(t *testing.T) {
	home := t.TempDir()
	if _, ok := winplugInstalled(home); ok {
		t.Fatal("nothing there")
	}
	_ = os.MkdirAll(winplugDir(home), 0o755)
	_ = os.WriteFile(filepath.Join(winplugDir(home), "app.json"), []byte(`{}`), 0o644)
	if _, ok := winplugInstalled(home); ok {
		t.Fatal("app.json alone is not a setup")
	}
}

func TestWinplugUnzipKeepsPluginsInTheirFolders(t *testing.T) {
	home := t.TempDir()
	zp := filepath.Join(t.TempDir(), "p.zip")
	f, _ := os.Create(zp)
	w := zip.NewWriter(f)
	for name, body := range map[string]string{
		"Big Synth/Big Synth.vst3/Contents/x86_64-win/Big Synth.vst3": "vst3",
		"Big Synth/Big Synth.vst3/Contents/Resources/a.png":           "png",
		"Comp.clap":                    "clap",
		"x64/Old.dll":                  "dll",
		"readme.txt":                   "no",
		"../evil.dll":                  "no",
		"Big Synth/../../../evil.vst3": "no",
	} {
		h, _ := w.Create(name)
		_, _ = h.Write([]byte(body))
	}
	_ = w.Close()
	_ = f.Close()
	n, err := winplugUnzip(home, zp)
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	pre := winplugPrefix(home)
	for _, p := range []string{
		filepath.Join(pre, winplugVST3, "Big Synth.vst3", "Contents", "x86_64-win", "Big Synth.vst3"),
		filepath.Join(pre, winplugVST3, "Big Synth.vst3", "Contents", "Resources", "a.png"),
		filepath.Join(pre, winplugCLAP, "Comp.clap"),
		filepath.Join(pre, winplugVST2, "Old.dll"),
	} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s", p)
		}
	}
	bad := 0
	_ = filepath.WalkDir(home, func(p string, e os.DirEntry, err error) error {
		if err == nil && strings.Contains(e.Name(), "evil") {
			bad++
		}
		return nil
	})
	if bad != 0 {
		t.Fatal("a path out of the zip's folder was written")
	}
}
