package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tidySetup(t *testing.T, jobs map[string]tidyJob) (home, data string) {
	t.Helper()
	home = t.TempDir()
	data = filepath.Join(home, "oros", "data")
	must(t, os.MkdirAll(data, 0o700))
	b, _ := json.Marshal(tidySettings{Ver: 1, Lang: "en", Jobs: jobs})
	must(t, os.WriteFile(filepath.Join(data, "tidy.json"), b, 0o600))
	return
}

func tidyFile(t *testing.T, p, body string, age time.Duration) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(p), 0o755))
	must(t, os.WriteFile(p, []byte(body), 0o644))
	at := time.Now().Add(-age)
	must(t, os.Chtimes(p, at, at))
}

func tidyHas(t *testing.T, p, body string) {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil || string(b) != body {
		t.Fatalf("%s: want %q, got %q (%v)", p, body, b, err)
	}
}

func TestTidyEverythingOffDoesNothing(t *testing.T) {
	home := t.TempDir()
	data := filepath.Join(home, "oros", "data")
	must(t, os.MkdirAll(data, 0o700))
	tidyFile(t, filepath.Join(home, "Downloads", "a.pdf"), "a", time.Hour)
	if done := tidyOnce(home, data, time.Now()); done != nil {
		t.Fatalf("no settings: %v", done)
	}
	tidyHas(t, filepath.Join(home, "Downloads", "a.pdf"), "a")
	for _, f := range []string{"tidy-state.json", "tidy.log"} {
		if _, err := os.Stat(filepath.Join(data, f)); err == nil {
			t.Fatalf("%s written with every job off", f)
		}
	}
	// What the panel shows by default: every job off.
	s := readTidy(data)
	for _, id := range tidyJobs {
		if s.Jobs[id].On {
			t.Fatalf("%s on by default", id)
		}
	}
}

func TestTidySortsDownloadsByKindNeverOverAFile(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"downloads": {On: true}})
	dl := filepath.Join(home, "Downloads")
	tidyFile(t, filepath.Join(dl, "report.pdf"), "new", time.Hour)
	tidyFile(t, filepath.Join(dl, "Documents", "report.pdf"), "old", 48*time.Hour)
	tidyFile(t, filepath.Join(dl, "photo.JPG"), "p", time.Hour)
	tidyFile(t, filepath.Join(dl, "song.flac"), "s", time.Hour)
	tidyFile(t, filepath.Join(dl, "thing.xyz"), "x", time.Hour)
	tidyFile(t, filepath.Join(dl, "fresh.zip"), "f", time.Minute)         // still settling
	tidyFile(t, filepath.Join(dl, "big.iso.part"), "b", time.Hour)        // part download
	tidyFile(t, filepath.Join(dl, "film.mp4.crdownload"), "c", time.Hour) // part download
	tidyFile(t, filepath.Join(dl, ".hidden"), "h", time.Hour)
	must(t, os.Symlink("/etc/hostname", filepath.Join(dl, "link.txt")))
	tidyFile(t, filepath.Join(dl, "sub", "deep.pdf"), "d", time.Hour)

	done := tidyOnce(home, data, time.Now())
	if done["downloads"] != 4 {
		t.Fatalf("moved %v", done)
	}
	tidyHas(t, filepath.Join(dl, "Documents", "report.pdf"), "old")
	tidyHas(t, filepath.Join(dl, "Documents", "report (2).pdf"), "new")
	tidyHas(t, filepath.Join(dl, "Pictures", "photo.JPG"), "p")
	tidyHas(t, filepath.Join(dl, "Audio", "song.flac"), "s")
	tidyHas(t, filepath.Join(dl, "Other", "thing.xyz"), "x")
	for _, stays := range []string{"fresh.zip", "big.iso.part", "film.mp4.crdownload", ".hidden", "sub/deep.pdf"} {
		if _, err := os.Stat(filepath.Join(dl, stays)); err != nil {
			t.Fatalf("%s moved: %v", stays, err)
		}
	}
	if fi, err := os.Lstat(filepath.Join(dl, "link.txt")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("link moved")
	}
	log, _ := os.ReadFile(filepath.Join(data, "tidy.log"))
	if !strings.Contains(string(log), "downloads 4") {
		t.Fatalf("log %q", log)
	}
	// A second run finds nothing and writes no new line.
	if done := tidyOnce(home, data, time.Now()); len(done) != 0 {
		t.Fatalf("second run %v", done)
	}
	log2, _ := os.ReadFile(filepath.Join(data, "tidy.log"))
	if string(log2) != string(log) {
		t.Fatal("empty run wrote to the log")
	}
}

func TestTidyGreekNamesAndAtMost40Moves(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"desktop": {On: true}})
	s := readTidy(data)
	s.Lang = "el"
	must(t, writeJSONFile(filepath.Join(data, "tidy.json"), s))
	desk := filepath.Join(home, "Desktop")
	for i := 0; i < 55; i++ {
		tidyFile(t, filepath.Join(desk, "note"+strings.Repeat("x", i%5)+string(rune('a'+i%26))+string(rune('a'+i/26))+".txt"), "n", time.Hour)
	}
	if done := tidyOnce(home, data, time.Now()); done["desktop"] != tidyMaxMoves {
		t.Fatalf("first run %v", done)
	}
	left, _ := filepath.Glob(filepath.Join(desk, "*.txt"))
	if len(left) != 15 {
		t.Fatalf("left %d", len(left))
	}
	if done := tidyOnce(home, data, time.Now()); done["desktop"] != 15 {
		t.Fatalf("second run %v", done)
	}
	in, _ := filepath.Glob(filepath.Join(desk, "Έγγραφα", "*.txt"))
	if len(in) != 55 {
		t.Fatalf("in Έγγραφα %d", len(in))
	}
}

func TestTidyReceiptsGoByMonthWithGreekWords(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"receipts": {On: true}, "downloads": {On: true}})
	dl := filepath.Join(home, "Downloads")
	tidyFile(t, filepath.Join(dl, "Τιμολόγιο ΔΕΗ.pdf"), "t", time.Hour)
	tidyFile(t, filepath.Join(dl, "Documents", "Receipt-123.PDF"), "r", time.Hour)
	tidyFile(t, filepath.Join(dl, "invoice.docx"), "i", time.Hour) // not a PDF: only sorted
	tidyFile(t, filepath.Join(dl, "book.pdf"), "b", time.Hour)
	tidyOnce(home, data, time.Now())
	month := time.Now().Add(-time.Hour).Format("2006-01")
	tidyHas(t, filepath.Join(home, "Documents", "Invoices", month, "Τιμολόγιο ΔΕΗ.pdf"), "t")
	tidyHas(t, filepath.Join(home, "Documents", "Invoices", month, "Receipt-123.PDF"), "r")
	tidyHas(t, filepath.Join(dl, "Documents", "invoice.docx"), "i")
	tidyHas(t, filepath.Join(dl, "Documents", "book.pdf"), "b")
}

func TestTidyArchiveOnlyOldFiles(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"archive": {On: true, Days: 30}})
	dl := filepath.Join(home, "Downloads")
	old := 40 * 24 * time.Hour
	tidyFile(t, filepath.Join(dl, "Pictures", "old.png"), "o", old)
	tidyFile(t, filepath.Join(dl, "Pictures", "new.png"), "n", 24*time.Hour)
	tidyFile(t, filepath.Join(dl, "loose.png"), "l", old) // root: not the archive's
	tidyOnce(home, data, time.Now())
	year := time.Now().Add(-old).Format("2006")
	tidyHas(t, filepath.Join(dl, "Archive", year, "Pictures", "old.png"), "o")
	tidyHas(t, filepath.Join(dl, "Pictures", "new.png"), "n")
	tidyHas(t, filepath.Join(dl, "loose.png"), "l")
}

func TestTidyChecksumsAreCheckedOnce(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"checksum": {On: true}})
	dl := filepath.Join(home, "Downloads")
	tidyFile(t, filepath.Join(dl, "good.iso"), "hello", time.Hour)
	tidyFile(t, filepath.Join(dl, "good.iso.sha256"), "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824  good.iso\n", time.Hour)
	tidyFile(t, filepath.Join(dl, "bad.iso"), "hullo", time.Hour)
	tidyFile(t, filepath.Join(dl, "bad.iso.sha256"), "2CF24DBA5FB0A30E26E83B2AC5B9E29E1B161E5C1FA7425E73043362938B9824\n", time.Hour)
	if done := tidyOnce(home, data, time.Now()); done["checksum"] != 2 {
		t.Fatalf("%v", done)
	}
	log, _ := os.ReadFile(filepath.Join(data, "tidy.log"))
	if !strings.Contains(string(log), "checksum ok: good.iso") || !strings.Contains(string(log), "checksum bad: bad.iso") {
		t.Fatalf("log %q", log)
	}
	if done := tidyOnce(home, data, time.Now()); done["checksum"] != 0 {
		t.Fatalf("checked again: %v", done)
	}
	tidyHas(t, filepath.Join(dl, "bad.iso"), "hullo") // never touched
}

func TestTidyScreenshotsByMonth(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"screenshots": {On: true}})
	dir := filepath.Join(home, "Pictures", "Screenshots")
	tidyFile(t, filepath.Join(dir, "Screenshot 1.png"), "s", time.Hour)
	tidyFile(t, filepath.Join(dir, ".shot-123.png"), "w", time.Hour) // being written (desk.go)
	tidyOnce(home, data, time.Now())
	tidyHas(t, filepath.Join(dir, time.Now().Add(-time.Hour).Format("2006-01"), "Screenshot 1.png"), "s")
	tidyHas(t, filepath.Join(dir, ".shot-123.png"), "w")
}

func TestTidyRendersAreCopiedOnceAndKept(t *testing.T) {
	home, data := tidySetup(t, map[string]tidyJob{"renders": {On: true, From: "REAPER Media"}})
	from := filepath.Join(home, "REAPER Media")
	tidyFile(t, filepath.Join(from, "mix.wav"), "v1", time.Hour)
	tidyFile(t, filepath.Join(from, "mix.rpp"), "project", time.Hour)
	tidyOnce(home, data, time.Now())
	to := filepath.Join(home, "Music", "Renders")
	tidyHas(t, filepath.Join(to, "mix.wav"), "v1")
	tidyHas(t, filepath.Join(from, "mix.wav"), "v1") // a copy, the source stays
	if _, err := os.Stat(filepath.Join(to, "mix.rpp")); err == nil {
		t.Fatal("not audio copied")
	}
	if done := tidyOnce(home, data, time.Now()); done["renders"] != 0 {
		t.Fatalf("copied again %v", done)
	}
	// A new render of the same name is a second copy, never over the first.
	tidyFile(t, filepath.Join(from, "mix.wav"), "v2!", 10*time.Minute)
	tidyOnce(home, data, time.Now())
	tidyHas(t, filepath.Join(to, "mix.wav"), "v1")
	tidyHas(t, filepath.Join(to, "mix (2).wav"), "v2!")
	if left, _ := filepath.Glob(filepath.Join(to, "*.oros-part")); len(left) != 0 {
		t.Fatalf("left %v", left)
	}
}

func TestTidyRendersFolderMustBeInHome(t *testing.T) {
	home := t.TempDir()
	if _, ok := tidyInHome(home, "../etc"); ok {
		t.Fatal("outside home allowed")
	}
	if _, ok := tidyInHome(home, "/etc"); ok {
		t.Fatal("absolute path allowed")
	}
	must(t, os.MkdirAll(filepath.Join(home, "Music"), 0o755))
	if p, ok := tidyInHome(home, "~/Music"); !ok || p != filepath.Join(home, "Music") {
		t.Fatalf("%q %v", p, ok)
	}
}

func TestTidySetKeepsOnlyKnownJobs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	raw := json.RawMessage(`{"downloads":{"on":true},"evil":{"on":true},"archive":{"on":true,"days":1},"receipts":{"on":true,"words":[" bill ",""]},"renders":{"on":true,"from":"../x"}}`)
	if r := tidySet(raw, "el"); r["ok"] != false || r["error"] != "no-folder" {
		t.Fatalf("renders outside home accepted: %v", r)
	}
	raw = json.RawMessage(`{"downloads":{"on":true},"evil":{"on":true},"archive":{"on":true,"days":1},"receipts":{"on":true,"words":[" bill ",""]}}`)
	if r := tidySet(raw, "el"); r["ok"] != true {
		t.Fatalf("%v", r)
	}
	s := readTidy(filepath.Join(home, "oros", "data"))
	if _, ok := s.Jobs["evil"]; ok || !s.Jobs["downloads"].On || s.Jobs["archive"].Days != tidyArchiveDef || s.Lang != "el" {
		t.Fatalf("%+v", s)
	}
	if w := s.Jobs["receipts"].Words; len(w) != 1 || w[0] != "bill" {
		t.Fatalf("words %v", w)
	}
}
