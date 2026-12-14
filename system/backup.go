package main

// Home backup and restore (K6, Chris 2026-12-14). System › Backup copies
// the signed-in user's home folder (orOS's data, the apps' settings, the
// usual folders) onto a disk plugged in, and puts it back on this or a
// new stick.
//
//   - "oros-system backup --to DIR" writes DIR/orOS-backup-<date>/ as
//     gzip'd tar parts of at most 1 GiB (FAT32 sticks hold 4 GiB a file
//     at most) and backup.json last: a folder without it is unfinished
//     and never offered back. It runs detached (it outlives the short
//     host process); progress goes to ~/oros/data/backup.json.
//   - Only the home folder's own file system is copied: ~/orOS (the
//     Drive folder, FUSE), phones and disks mounted inside are other file
//     systems and are left out, and so are caches, the trash, Steam's
//     games and Flatpak apps (both come back from their stores).
//   - "--restore DIR" unpacks into ~/.oros-restore (never over the files
//     in use): every name is checked (relative, no "..", only folders,
//     files and links). "--apply" runs in oros-session before labwc
//     starts, so nothing has a file open: each file moves into place
//     (the backup wins over the file of the same name; files the backup
//     does not have stay). The panel then starts orOS again.

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

const (
	backupPrefix  = "orOS-backup-"
	backupManifst = "backup.json"
	restoreDir    = ".oros-restore"
)

// backupPart is the size of one part file.
var backupPart int64 = 1 << 30

// backupSkip are home paths never copied (they come back by themselves).
var backupSkip = []string{
	".cache", ".local/share/Trash", ".local/share/flatpak", ".var/app/com.valvesoftware.Steam/.cache",
	".local/share/Steam/steamapps", ".var/app/com.valvesoftware.Steam/.local/share/Steam/steamapps",
	restoreDir, "oros/data/backup.json",
}

var backupName = regexp.MustCompile(`^orOS-backup-\d{4}-\d{2}-\d{2}-\d{4}$`)

// backupInfo is backup.json: what a finished backup holds.
type backupInfo struct {
	User  string    `json:"user"`
	Host  string    `json:"host"`
	Made  time.Time `json:"made"`
	Bytes int64     `json:"bytes"` // the files' size before packing
	Files int       `json:"files"`
	Parts int       `json:"parts"`
}

func backupProgressFile(home string) string {
	return filepath.Join(home, "oros", "data", "backup.json")
}

func writeBackupProgress(home string, p progress) {
	b, _ := json.Marshal(p)
	tmp := backupProgressFile(home) + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, backupProgressFile(home))
	}
}

func skipped(rel string) bool {
	for _, s := range backupSkip {
		if rel == s || strings.HasPrefix(rel, s+"/") {
			return true
		}
	}
	return false
}

// homeFiles lists what a backup of home holds (same file system only)
// and their size.
func homeFiles(home string) (list []string, total int64, err error) {
	var dev uint64
	if st, err := os.Stat(home); err == nil {
		dev = uint64(st.Sys().(*syscall.Stat_t).Dev)
	} else {
		return nil, 0, err
	}
	err = filepath.WalkDir(home, func(p string, e fs.DirEntry, err error) error {
		if p == home {
			return err
		}
		rel, _ := filepath.Rel(home, p)
		rel = filepath.ToSlash(rel)
		if err != nil || skipped(rel) {
			if e != nil && e.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, ierr := e.Info()
		if ierr != nil {
			return nil
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && uint64(st.Dev) != dev {
			if e.IsDir() {
				return filepath.SkipDir // another file system mounted here (~/orOS, a phone)
			}
			return nil
		}
		switch {
		case info.Mode().IsRegular():
			total += info.Size()
		case info.IsDir(), info.Mode()&fs.ModeSymlink != 0:
		default:
			return nil // sockets, pipes, devices
		}
		list = append(list, rel)
		return nil
	})
	return list, total, err
}

// partWriter cuts one stream into part-000, part-001, … of backupPart.
type partWriter struct {
	dir   string
	n     int
	f     *os.File
	left  int64
	total int64
}

func (w *partWriter) Write(b []byte) (int, error) {
	done := 0
	for len(b) > 0 {
		if w.f == nil || w.left == 0 {
			if w.f != nil {
				if err := w.f.Close(); err != nil {
					return done, err
				}
			}
			f, err := os.Create(filepath.Join(w.dir, fmt.Sprintf("part-%03d", w.n)))
			if err != nil {
				return done, err
			}
			w.f, w.left = f, backupPart
			w.n++
		}
		k := int64(len(b))
		if k > w.left {
			k = w.left
		}
		m, err := w.f.Write(b[:k])
		done += m
		w.left -= int64(m)
		w.total += int64(m)
		if err != nil {
			return done, err
		}
		b = b[m:]
	}
	return done, nil
}

func (w *partWriter) Close() error {
	if w.f == nil {
		return nil
	}
	if err := w.f.Sync(); err != nil {
		w.f.Close()
		return err
	}
	return w.f.Close()
}

// diskFree is the space left on dir's disk.
var diskFree = func(dir string) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}

var errNoRoom = errors.New("no-room")

// makeBackup copies home into a new backup folder in dir.
func makeBackup(home, dir string, now time.Time, step func(string, int)) (string, error) {
	step("list", 0)
	list, total, err := homeFiles(home)
	if err != nil {
		return "", err
	}
	if free, err := diskFree(dir); err == nil && free < total+(64<<20) {
		return "", errNoRoom // packed it may shrink, but it is not promised
	}
	out := filepath.Join(dir, backupPrefix+now.Format("2006-01-02-1504"))
	if err := os.Mkdir(out, 0o700); err != nil {
		return "", err
	}
	pw := &partWriter{dir: out}
	gz, _ := gzip.NewWriterLevel(pw, gzip.BestSpeed)
	tw := tar.NewWriter(gz)
	var done int64
	files := 0
	last := -1
	for _, rel := range list {
		p := filepath.Join(home, filepath.FromSlash(rel))
		info, err := os.Lstat(p)
		if err != nil {
			continue // gone meanwhile
		}
		link := ""
		if info.Mode()&fs.ModeSymlink != 0 {
			if link, err = os.Readlink(p); err != nil {
				continue
			}
		}
		h, err := tar.FileInfoHeader(info, link)
		if err != nil {
			continue
		}
		h.Name, h.Uname, h.Gname, h.Uid, h.Gid = rel, "", "", 0, 0
		if info.IsDir() {
			h.Name += "/"
		}
		if info.Mode().IsRegular() {
			f, err := os.Open(p)
			if err != nil {
				continue // unreadable: left out
			}
			if err := tw.WriteHeader(h); err != nil {
				f.Close()
				return out, err
			}
			n, err := io.CopyN(tw, f, info.Size())
			f.Close()
			if err != nil {
				// A file that shrank while copied: the tar must still be
				// whole, so it is padded with zeros to the size given.
				if errors.Is(err, io.EOF) {
					if _, err := io.CopyN(tw, zeroReader{}, info.Size()-n); err != nil {
						return out, err
					}
				} else {
					return out, err
				}
			}
			done += info.Size()
			files++
		} else if err := tw.WriteHeader(h); err != nil {
			return out, err
		}
		if pct := int(done * 99 / max(total, 1)); pct != last {
			last = pct
			step("copy", pct)
		}
	}
	if err := tw.Close(); err != nil {
		return out, err
	}
	if err := gz.Close(); err != nil {
		return out, err
	}
	if err := pw.Close(); err != nil {
		return out, err
	}
	hn, _ := os.Hostname()
	u := filepath.Base(home)
	b, _ := json.MarshalIndent(backupInfo{User: u, Host: hn, Made: now.UTC(), Bytes: total, Files: files, Parts: pw.n}, "", " ")
	if err := os.WriteFile(filepath.Join(out, backupManifst), b, 0o600); err != nil {
		return out, err
	}
	return out, nil
}

type zeroReader struct{}

func (zeroReader) Read(b []byte) (int, error) {
	clear(b)
	return len(b), nil
}

// readBackup checks a backup folder: a finished one with its parts.
func readBackup(dir string) (backupInfo, error) {
	var bi backupInfo
	if !backupName.MatchString(filepath.Base(dir)) {
		return bi, errors.New("not a backup")
	}
	b, err := os.ReadFile(filepath.Join(dir, backupManifst))
	if err != nil {
		return bi, errors.New("unfinished backup")
	}
	if err := json.Unmarshal(b, &bi); err != nil || bi.Parts < 1 || bi.Parts > 100000 {
		return bi, errors.New("damaged backup")
	}
	for i := 0; i < bi.Parts; i++ {
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("part-%03d", i))); err != nil {
			return bi, errors.New("damaged backup: a part is missing")
		}
	}
	return bi, nil
}

// safeRel accepts a tar name that stays inside the folder.
func safeRel(name string) (string, bool) {
	name = strings.TrimSuffix(name, "/")
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return "", false
	}
	c := filepath.Clean(name)
	if c == "." || c == ".." || strings.HasPrefix(c, "../") || c != name {
		return "", false
	}
	return c, true
}

// unpackBackup puts a backup into home/.oros-restore (a new, empty one).
func unpackBackup(home, dir string, step func(string, int)) error {
	bi, err := readBackup(dir)
	if err != nil {
		return err
	}
	stage := filepath.Join(home, restoreDir)
	if err := os.RemoveAll(stage); err != nil {
		return err
	}
	if err := os.Mkdir(stage, 0o700); err != nil {
		return err
	}
	if free, err := diskFree(home); err == nil && free < bi.Bytes+(256<<20) {
		os.RemoveAll(stage)
		return errNoRoom
	}
	var parts []io.Reader
	for i := 0; i < bi.Parts; i++ {
		f, err := os.Open(filepath.Join(dir, fmt.Sprintf("part-%03d", i)))
		if err != nil {
			return err
		}
		defer f.Close()
		parts = append(parts, f)
	}
	gz, err := gzip.NewReader(io.MultiReader(parts...))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	var done int64
	last := -1
	fail := func(err error) error { os.RemoveAll(stage); return err }
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fail(fmt.Errorf("damaged backup: %w", err))
		}
		rel, ok := safeRel(h.Name)
		if !ok || skipped(rel) {
			continue
		}
		p := filepath.Join(stage, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return fail(err)
		}
		mode := fs.FileMode(h.Mode) & 0o777
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(p, mode|0o700); err != nil {
				return fail(err)
			}
		case tar.TypeReg:
			f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode|0o600)
			if err != nil {
				return fail(err)
			}
			_, err = io.CopyN(f, tr, h.Size)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return fail(err)
			}
			_ = os.Chtimes(p, h.ModTime, h.ModTime)
			done += h.Size
		case tar.TypeSymlink:
			if err := os.Symlink(h.Linkname, p); err != nil {
				return fail(err)
			}
		}
		if pct := int(done * 99 / max(bi.Bytes, 1)); pct != last {
			last = pct
			step("unpack", pct)
		}
	}
	// Gzip's checksum is checked at the end of the stream.
	if _, err := io.Copy(io.Discard, gz); err != nil {
		return fail(fmt.Errorf("damaged backup: %w", err))
	}
	return os.WriteFile(filepath.Join(stage, ".oros-ready"), []byte(dir+"\n"), 0o600)
}

// applyRestore moves an unpacked backup into home (oros-session, before
// anything runs). Nothing happens without the ready mark.
func applyRestore(home string) error {
	stage := filepath.Join(home, restoreDir)
	if _, err := os.Stat(filepath.Join(stage, ".oros-ready")); err != nil {
		return nil
	}
	var names []string
	err := filepath.WalkDir(stage, func(p string, e fs.DirEntry, err error) error {
		if err != nil || p == stage || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(stage, p)
		if rel != ".oros-ready" {
			names = append(names, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(names)
	var firstErr error
	for _, rel := range names {
		dst := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			// A file where the backup has a folder: the backup wins.
			if fi, serr := os.Lstat(filepath.Dir(dst)); serr == nil && !fi.IsDir() {
				os.Remove(filepath.Dir(dst))
				err = os.MkdirAll(filepath.Dir(dst), 0o700)
			}
			if err != nil {
				firstErr = cmp(firstErr, err)
				continue
			}
		}
		if fi, err := os.Lstat(dst); err == nil && fi.IsDir() && fi.Mode()&fs.ModeSymlink == 0 {
			os.RemoveAll(dst) // a folder where the backup has a file
		}
		if err := os.Rename(filepath.Join(stage, rel), dst); err != nil {
			firstErr = cmp(firstErr, err)
		}
	}
	if firstErr != nil {
		return firstErr // the rest stays staged and is tried again
	}
	return os.RemoveAll(stage)
}

func cmp(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// findBackups lists finished backups at the top of the mounted disks.
func findBackups(mounts []string) []reply {
	var out []reply
	for _, m := range mounts {
		ents, _ := os.ReadDir(m)
		for _, e := range ents {
			if !e.IsDir() || !backupName.MatchString(e.Name()) {
				continue
			}
			dir := filepath.Join(m, e.Name())
			if bi, err := readBackup(dir); err == nil {
				out = append(out, reply{"dir": dir, "user": bi.User, "host": bi.Host, "made": bi.Made, "bytes": bi.Bytes, "files": bi.Files})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["dir"].(string) > out[j]["dir"].(string) })
	return out
}

// mountedDisks are the writable disks the panel can back up to (mounted
// by orOS under /media).
func mountedDisks() []string {
	vols, err := listVolumes()
	if err != nil {
		return nil
	}
	var out []string
	for _, v := range vols {
		if v.Mount != "" && !v.ReadOnly && strings.HasPrefix(v.Mount, "/media/") {
			out = append(out, v.Mount)
		}
	}
	return out
}

func backupMain(args []string) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(args) == 1 && args[0] == "--apply" {
		if err := applyRestore(home); err != nil {
			fmt.Fprintln(os.Stderr, "restore:", err)
			return 1
		}
		return 0
	}
	if len(args) != 2 || (args[0] != "--to" && args[0] != "--restore") {
		fmt.Fprintln(os.Stderr, "usage: oros-system backup --to DIR | --restore DIR | --apply")
		return 2
	}
	step := func(s string, pct int) { writeBackupProgress(home, progress{Step: s, Percent: pct}) }
	var out string
	if args[0] == "--to" {
		out, err = makeBackup(home, args[1], time.Now(), step)
		if err != nil && out != "" {
			os.RemoveAll(out) // never leave half a backup behind
		}
	} else {
		err = unpackBackup(home, args[1], step)
		out = "restore"
	}
	if err != nil {
		writeBackupProgress(home, progress{Step: "error", Done: true, Error: err.Error()})
		return 1
	}
	writeBackupProgress(home, progress{Step: "done", Percent: 100, Done: true, Version: out})
	return 0
}

// ---------- host commands (System › Backup) ----------

func backupList() reply {
	disks := mountedDisks()
	if disks == nil {
		disks = []string{}
	}
	found := findBackups(disks)
	if found == nil {
		found = []reply{}
	}
	return reply{"ok": true, "disks": disks, "backups": found}
}

// backupStart runs "backup --to" or "--restore" detached; dir must be one
// of the disks (or a backup on one) that backup.list gave.
func backupStart(restore bool, dir string) reply {
	ok := false
	for _, m := range mountedDisks() {
		if restore && filepath.Dir(dir) == m && backupName.MatchString(filepath.Base(dir)) {
			ok = true
		} else if !restore && dir == m {
			ok = true
		}
	}
	if !ok {
		return reply{"ok": false, "error": "no such disk"}
	}
	home, _ := os.UserHomeDir()
	// A run that stopped writing for 10 minutes (the computer went off)
	// is over.
	if p := readProgress(backupProgressFile(home)); p["running"] == true {
		if fi, err := os.Stat(backupProgressFile(home)); err == nil && time.Since(fi.ModTime()) < 10*time.Minute {
			return reply{"ok": false, "error": "busy"}
		}
	}
	writeBackupProgress(home, progress{Step: "start"})
	flag := "--to"
	if restore {
		flag = "--restore"
	}
	cmd := exec.Command("/opt/oros/oros-system", "backup", flag, dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("backup.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true}
}
