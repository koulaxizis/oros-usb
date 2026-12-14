package main

// Move from Windows (K7, Chris 2026-12-14). System › Backup › "From
// Windows" finds the Windows user folders on a disk opened in Files
// (the computer's own Windows disk, an old disk in a case) and copies
// Documents, Pictures, Music, Videos, Downloads and Desktop into the
// same folders of the home folder, where orOS Drive can mirror them.
//
//   - Read only on the Windows side: nothing there is changed.
//   - A file already here with the same size is left alone (a second run
//     carries on); one with other content keeps its name and the
//     Windows one comes beside it as "name (Windows).ext". Nothing here
//     is overwritten.
//   - Windows' own files (desktop.ini, Thumbs.db, the recycle bin) and
//     links are left out; a file Windows keeps only in OneDrive (no
//     content on the disk) cannot be read and is counted as skipped.
//   - It runs detached ("oros-system winmove --from DIR"), with progress
//     in ~/oros/data/winmove.json, and needs room for what it copies.

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// winFolders are the Windows user folders copied, by their names on
// disk (the same names in the home folder).
var winFolders = []string{"Documents", "Pictures", "Music", "Videos", "Downloads", "Desktop"}

var winJunk = map[string]bool{"desktop.ini": true, "thumbs.db": true, "$recycle.bin": true, "my music": true, "my pictures": true, "my videos": true}

var winSystemUsers = map[string]bool{"public": true, "default": true, "default user": true, "all users": true, "defaultapppool": true, "wdagutilityaccount": true}

func winMoveProgressFile(home string) string {
	return filepath.Join(home, "oros", "data", "winmove.json")
}

// winUsers lists the Windows user folders on the mounted disks.
func winUsers(mounts []string) []reply {
	out := []reply{}
	for _, m := range mounts {
		ents, _ := os.ReadDir(filepath.Join(m, "Users"))
		for _, e := range ents {
			if !e.IsDir() || winSystemUsers[strings.ToLower(e.Name())] {
				continue
			}
			dir := filepath.Join(m, "Users", e.Name())
			var has []string
			for _, f := range winFolders {
				if fi, err := os.Stat(filepath.Join(dir, f)); err == nil && fi.IsDir() {
					has = append(has, f)
				}
			}
			if len(has) > 0 {
				out = append(out, reply{"dir": dir, "user": e.Name(), "disk": filepath.Base(m), "folders": has})
			}
		}
	}
	return out
}

type winFile struct {
	src, dst string
	size     int64
}

// winPlan lists what a move copies: every regular file of the six
// folders that is not here already with the same size.
func winPlan(from, home string) (todo []winFile, total int64, skipped int) {
	for _, f := range winFolders {
		root := filepath.Join(from, f)
		if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
			continue // this user has no such folder
		}
		_ = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				skipped++
				if e != nil && e.IsDir() && p != root {
					return filepath.SkipDir
				}
				return nil
			}
			if winJunk[strings.ToLower(e.Name())] {
				if e.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if e.IsDir() || !e.Type().IsRegular() {
				return nil // folders come with their files; links are left out
			}
			info, err := e.Info()
			if err != nil {
				skipped++
				return nil
			}
			rel, _ := filepath.Rel(from, p)
			dst := filepath.Join(home, rel)
			if fi, err := os.Stat(dst); err == nil {
				if fi.Size() == info.Size() {
					return nil // here already
				}
				ext := filepath.Ext(dst)
				dst = strings.TrimSuffix(dst, ext) + " (Windows)" + ext
				if fi, err := os.Stat(dst); err == nil && fi.Size() == info.Size() {
					return nil
				}
			}
			todo = append(todo, winFile{src: p, dst: dst, size: info.Size()})
			total += info.Size()
			return nil
		})
	}
	return todo, total, skipped
}

// copyNew copies src to dst through a temporary name; dst must not
// exist (nothing here is overwritten).
func copyNew(src, dst string, mtime time.Time) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".oros-part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		_ = os.Chtimes(tmp, mtime, mtime)
		if _, serr := os.Lstat(dst); serr == nil {
			err = fs.ErrExist
		} else {
			err = os.Rename(tmp, dst)
		}
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// winMove copies a Windows user folder's six folders into home.
func winMove(from, home string, step func(string, int)) (copied, skipped int, err error) {
	step("list", 0)
	todo, total, skipped := winPlan(from, home)
	if free, ferr := diskFree(home); ferr == nil && free < total+(256<<20) {
		return 0, skipped, errNoRoom
	}
	var done int64
	last := -1
	for _, f := range todo {
		info, serr := os.Stat(f.src)
		if serr != nil || copyNew(f.src, f.dst, info.ModTime()) != nil {
			skipped++ // in OneDrive only, unreadable, or taken meanwhile
		} else {
			copied++
		}
		done += f.size
		if pct := int(done * 99 / max(total, 1)); pct != last {
			last = pct
			step("copy", pct)
		}
	}
	return copied, skipped, nil
}

func winMoveMain(args []string) int {
	home, err := os.UserHomeDir()
	if err != nil || len(args) != 2 || args[0] != "--from" {
		fmt.Fprintln(os.Stderr, "usage: oros-system winmove --from DIR")
		return 2
	}
	report := func(p progress) {
		writeProgressFile(winMoveProgressFile(home), p)
	}
	copied, skipped, err := winMove(args[1], home, func(s string, pct int) { report(progress{Step: s, Percent: pct}) })
	if err != nil {
		report(progress{Step: "error", Done: true, Error: err.Error()})
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true, Version: fmt.Sprintf("%d/%d", copied, skipped)})
	return 0
}

func writeProgressFile(file string, p progress) {
	b, _ := json.Marshal(p)
	tmp := file + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, file)
	}
}

// winMoveStart runs the move detached; dir must be a Windows user folder
// that backup.list found.
func winMoveStart(dir string) reply {
	ok := false
	for _, u := range winUsers(mountedDisks()) {
		if u["dir"] == dir {
			ok = true
		}
	}
	if !ok {
		return reply{"ok": false, "error": "no such folder"}
	}
	home, _ := os.UserHomeDir()
	if p := readProgress(winMoveProgressFile(home)); p["running"] == true {
		if fi, err := os.Stat(winMoveProgressFile(home)); err == nil && time.Since(fi.ModTime()) < 10*time.Minute {
			return reply{"ok": false, "error": "busy"}
		}
	}
	writeProgressFile(winMoveProgressFile(home), progress{Step: "start"})
	cmd := exec.Command("/opt/oros/oros-system", "winmove", "--from", dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("winmove.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true}
}
