package main

import (
	"os"
	"path/filepath"
	"testing"
)

// K7: the Windows user folders are found on a mounted disk and copied
// into home; nothing here is overwritten, Windows' own files stay out,
// and a second run copies nothing again.
func TestMoveFromWindows(t *testing.T) {
	disk, home := t.TempDir(), t.TempDir()
	u := filepath.Join(disk, "Users", "Chris")
	writeFile(t, filepath.Join(u, "Documents/book.odt"), "novel")
	writeFile(t, filepath.Join(u, "Documents/desktop.ini"), "junk")
	writeFile(t, filepath.Join(u, "Pictures/a/photo.jpg"), "jpeg")
	writeFile(t, filepath.Join(u, "AppData/x.dat"), "not copied")
	writeFile(t, filepath.Join(disk, "Users", "Public", "Documents/p.txt"), "public")
	writeFile(t, filepath.Join(home, "Documents/book.odt"), "mine, other content")

	users := winUsers([]string{disk})
	if len(users) != 1 || users[0]["dir"] != u {
		t.Fatal(users)
	}
	copied, skipped, err := winMove(u, home, func(string, int) {})
	if err != nil || copied != 2 || skipped != 0 {
		t.Fatal(copied, skipped, err)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "Documents/book.odt")); string(b) != "mine, other content" {
		t.Fatal("overwrote a file here")
	}
	if b, _ := os.ReadFile(filepath.Join(home, "Documents/book (Windows).odt")); string(b) != "novel" {
		t.Fatal("the Windows copy is not beside it")
	}
	if b, _ := os.ReadFile(filepath.Join(home, "Pictures/a/photo.jpg")); string(b) != "jpeg" {
		t.Fatal("photo")
	}
	for _, p := range []string{"Documents/desktop.ini", "AppData/x.dat"} {
		if _, err := os.Stat(filepath.Join(home, p)); err == nil {
			t.Fatal(p, "copied")
		}
	}
	if copied, _, _ := winMove(u, home, func(string, int) {}); copied != 0 {
		t.Fatal("a second run copied again:", copied)
	}
}
