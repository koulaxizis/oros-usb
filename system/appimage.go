package main

// AppImage programs downloaded from the internet (beta.14 report: the NULL
// JSFX Hub AppImage did not open on a click). Chromium saves a download
// without the execute bit and orOS had no way to start one.
//
//   - "appimage.list": the AppImages in Downloads and Desktop, newest first.
//   - "appimage.open" {path, lang}: only a file that appimage.list offered
//     and that really is an AppImage (an ELF file with the AppImage mark
//     at byte 8). It gets the execute bit for its owner (nothing else of the
//     file changes) and starts on labwc like a Flatpak program, in orOS's
//     language, its output in appimage-run.log; orOS takes the screen back
//     when it ends. The page asks before the first start of each file.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// appImageShell runs the program and gives orOS the screen back.
const appImageShell = `"$1"; echo "== exit $?"; "$2" windows --fill; exit 0`

// appImageDirs are the folders appimage.list looks in.
func appImageDirs(home string) []string {
	h := filesHome(home)
	return []string{filepath.Join(h, "Downloads"), filepath.Join(h, "Desktop")}
}

// isAppImage: an ELF file with the AppImage type 1 or 2 mark.
func isAppImage(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 11)
	if _, err := io.ReadFull(f, b); err != nil {
		return false
	}
	return bytes.Equal(b[:4], []byte("\x7fELF")) && b[8] == 'A' && b[9] == 'I' && (b[10] == 1 || b[10] == 2)
}

type appImageFile struct {
	path string
	name string
	size int64
	t    time.Time
}

func appImageFiles(home string) []appImageFile {
	var l []appImageFile
	for _, dir := range appImageDirs(home) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if strings.HasPrefix(e.Name(), ".") || !strings.EqualFold(filepath.Ext(e.Name()), ".appimage") {
				continue
			}
			info, err := e.Info()
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			l = append(l, appImageFile{filepath.Join(dir, e.Name()), e.Name(), info.Size(), info.ModTime()})
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].t.After(l[j].t) })
	if len(l) > 50 {
		l = l[:50]
	}
	return l
}

func appImageList() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	files := []map[string]any{}
	for _, f := range appImageFiles(home) {
		files = append(files, map[string]any{"path": f.path, "name": f.name, "mb": f.size >> 20})
	}
	return reply{"ok": true, "files": files}
}

var (
	appImageWait = 8 * time.Second
	// appImageSelf is the program the shell calls back (tests: /bin/true).
	appImageSelf = selfPath
)

func appImageOpen(path, lang string) reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	for _, f := range appImageFiles(home) {
		if f.path != path {
			continue
		}
		if !isAppImage(path) {
			return reply{"ok": false, "error": "not an AppImage"}
		}
		info, err := os.Stat(path)
		if err != nil {
			return fail(err, "")
		}
		if info.Mode().Perm()&0o100 == 0 {
			if err := os.Chmod(path, info.Mode().Perm()|0o100); err != nil {
				return fail(err, "")
			}
		}
		return startProgram(appImageShell, "appimage-run.log", appImageWait, programEnv(lang), path, appImageSelf())
	}
	return reply{"ok": false, "error": "not an AppImage from Downloads or Desktop"}
}
