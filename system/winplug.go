package main

// Windows plugins for orOS Studio (wave V1, Chris 2026-12-11: «Προχωράμε με
// γενική υποστήριξη»). orOS Bridge on the stick loads VST3 and CLAP plugins
// from ~/.vst3 and ~/.clap; yabridge puts a small Linux plugin there for
// each Windows one, which runs the Windows plugin in Wine. So Studio needs
// no change: after one click here, a plugin's own Windows installer (or a
// loose .vst3, .clap or .dll) is all it takes.
//
//   - "Windows plugins" (System panel, also a builtin of the software
//     center): "oros-system winplug --fetch" downloads Wine and yabridge at
//     the versions pinned below (the same as oros-bridge's
//     tests/yabridge.env, which CI proves with a real Windows build of the
//     Bridge's test plugin), checks their SHA-256, unpacks Wine into
//     ~/.local/share/oros-winplug/wine and yabridge into
//     ~/.local/share/yabridge (where yabridge looks for itself), makes the
//     Wine prefix ~/.local/share/oros-winplug/prefix and tells yabridgectl
//     the three folders Windows installers put plugins in. All of it lives
//     on the persistence partition, since the system starts fresh at every
//     boot. yabridge 5.1.1 works with Wine up to 9.21; the WoW64 build
//     needs no 32-bit system libraries and runs 32-bit installers (32-bit
//     plugins themselves do not load).
//   - "winplug.add" {path}: a file from the Downloads folder (only those
//     winplug.status lists): an .exe or .msi installer runs in the prefix
//     (its window over orOS, through XWayland), a .vst3, .clap or .dll is
//     copied to its folder, a .zip is opened and its plugins copied; then
//     yabridgectl sync. Studio's "Look for plugins" then finds them.
//   - oros-kiosk starts orOS Bridge with WINELOADER from "winplug --loader",
//     so yabridge uses this Wine and not a system one.

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// The pins (oros-bridge tests/yabridge.env).
var (
	winplugWine = winplugPin{
		URL:    "https://github.com/Kron4ek/Wine-Builds/releases/download/9.21/wine-9.21-staging-amd64-wow64.tar.xz",
		SHA256: "4e4697611a50b3b982609ed9f22f112f9e6dd3918f8acccb186f14172651c234",
		Name:   "Wine Staging 9.21",
		Max:    200 << 20,
	}
	winplugYabridge = winplugPin{
		URL:    "https://github.com/robbert-vdh/yabridge/releases/download/5.1.1/yabridge-5.1.1.tar.gz",
		SHA256: "d11f0307412b5566b09a75ed4aa191266db56d22f4de4d20e4fbde6296cd1a47",
		Name:   "yabridge 5.1.1",
		Max:    50 << 20,
	}
)

const (
	winplugNeedMB = 2048
	// Windows' own plugin folders inside the prefix.
	winplugVST3 = "drive_c/Program Files/Common Files/VST3"
	winplugCLAP = "drive_c/Program Files/Common Files/CLAP"
	winplugVST2 = "drive_c/Program Files/Steinberg/VstPlugins"
)

type winplugPin struct {
	URL, SHA256, Name string
	Max               int64
}

func winplugDir(home string) string      { return filepath.Join(home, ".local", "share", "oros-winplug") }
func yabridgeDir(home string) string     { return filepath.Join(home, ".local", "share", "yabridge") }
func winplugPrefix(home string) string   { return filepath.Join(winplugDir(home), "prefix") }
func winplugLoader(home string) string   { return filepath.Join(winplugDir(home), "wine", "bin", "wine") }
func winplugProgress(home string) string { return filepath.Join(home, "oros", "data", "winplug.json") }
func winplugBusy(home string) bool       { return lockBusy(filepath.Join(winplugDir(home), ".lock")) }

// winplugApp is what a finished setup leaves in <dir>/app.json.
type winplugApp struct {
	Wine     string `json:"wine"`
	Yabridge string `json:"yabridge"`
}

func winplugInstalled(home string) (winplugApp, bool) {
	var a winplugApp
	b, err := os.ReadFile(filepath.Join(winplugDir(home), "app.json"))
	if err != nil || json.Unmarshal(b, &a) != nil {
		return a, false
	}
	if _, err := os.Stat(winplugLoader(home)); err != nil {
		return a, false
	}
	if _, err := os.Stat(filepath.Join(yabridgeDir(home), "yabridgectl")); err != nil {
		return a, false
	}
	return a, true
}

// winplugEnv is the environment Wine and yabridge run with.
func winplugEnv(home string) []string {
	bin := filepath.Dir(winplugLoader(home))
	return append(os.Environ(),
		"WINEPREFIX="+winplugPrefix(home),
		"WINELOADER="+winplugLoader(home),
		"WINEDEBUG=-all",
		// no prompts for Mono and Gecko: plugin installers do not need them
		"WINEDLLOVERRIDES=mscoree,mshtml=",
		"PATH="+bin+":"+yabridgeDir(home)+":"+os.Getenv("PATH"))
}

var winplugRun = func(home, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = winplugEnv(home)
	cmd.Dir = home
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// winplugExts are the files winplug.add takes.
var winplugExts = map[string]bool{".exe": true, ".msi": true, ".zip": true, ".vst3": true, ".clap": true, ".dll": true}

// winplugCandidates are the files in Downloads it offers, newest first.
func winplugCandidates(home string) []string {
	dir := filepath.Join(filesHome(home), "Downloads")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	type f struct {
		p string
		t time.Time
	}
	var l []f
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !winplugExts[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		// a .vst3 can be a bundle folder; the others are files
		if info.IsDir() && strings.ToLower(filepath.Ext(e.Name())) != ".vst3" {
			continue
		}
		l = append(l, f{filepath.Join(dir, e.Name()), info.ModTime()})
	}
	sort.Slice(l, func(i, j int) bool { return l[i].t.After(l[j].t) })
	var out []string
	for i, x := range l {
		if i == 50 {
			break
		}
		out = append(out, x.p)
	}
	return out
}

// winplugPlugins lists the bridged plugins (yabridge's Linux side).
func winplugPlugins(home string) []string {
	var out []string
	for _, d := range []string{filepath.Join(home, ".vst3", "yabridge"), filepath.Join(home, ".clap", "yabridge")} {
		_ = filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext == ".vst3" || ext == ".clap" {
				out = append(out, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+" ("+strings.ToUpper(ext[1:])+")")
				if e.IsDir() {
					return filepath.SkipDir
				}
			}
			return nil
		})
	}
	// VST2: yabridge's .so next to the .dll
	_ = filepath.WalkDir(filepath.Join(winplugPrefix(home), winplugVST2), func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".so") {
			if _, err := os.Stat(strings.TrimSuffix(p, ".so") + ".dll"); err == nil {
				out = append(out, strings.TrimSuffix(filepath.Base(p), ".so")+" (VST2)")
			}
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func winplugStatus() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	r := readProgress(winplugProgress(home))
	r["running"] = winplugBusy(home)
	a, ok := winplugInstalled(home)
	r["installed"] = ok
	r["persistent"] = persistenceTarget() != ""
	r["mb"] = 400
	if ok {
		r["version"] = a.Wine + " · " + a.Yabridge
		files := []reply{}
		for _, p := range winplugCandidates(home) {
			files = append(files, reply{"path": p, "name": filepath.Base(p)})
		}
		r["files"] = files
		r["plugins"] = winplugPlugins(home)
	}
	return r
}

// winplugStart runs "winplug --fetch" or "winplug --add F" in the
// background; the panel follows winplug.status.
func winplugStart(args ...string) reply {
	if persistenceTarget() == "" {
		return reply{"ok": false, "error": "no persistence"}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if err := os.MkdirAll(winplugDir(home), 0o700); err != nil {
		return fail(err, "")
	}
	if winplugBusy(home) {
		return reply{"ok": true, "running": true}
	}
	if args[0] == "--fetch" {
		if mb := freeMB(home); mb >= 0 && mb < winplugNeedMB {
			return reply{"ok": false, "error": "no space", "needMB": winplugNeedMB}
		}
	}
	_ = os.Remove(winplugProgress(home))
	cmd := exec.Command(selfPath(), append([]string{"winplug"}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("winplug.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	time.Sleep(300 * time.Millisecond)
	return reply{"ok": true, "running": true}
}

func winplugInstall() reply { return winplugStart("--fetch") }

// winplugAdd only takes a file that winplug.status offered.
func winplugAdd(path string) reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if _, ok := winplugInstalled(home); !ok {
		return reply{"ok": false, "error": "Windows plugins are not set up"}
	}
	for _, p := range winplugCandidates(home) {
		if p == path {
			return winplugStart("--add", p)
		}
	}
	return reply{"ok": false, "error": "not a file from Downloads"}
}

// winplugRemove deletes Wine, yabridge, the prefix (the Windows plugins
// installed in it) and yabridge's Linux side of them.
func winplugRemove() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if winplugBusy(home) {
		return reply{"ok": false, "error": "Windows plugins are being set up"}
	}
	for _, d := range []string{winplugDir(home), yabridgeDir(home), filepath.Join(home, ".vst3", "yabridge"),
		filepath.Join(home, ".clap", "yabridge"), filepath.Join(home, ".config", "yabridgectl")} {
		if err := os.RemoveAll(d); err != nil {
			return fail(err, "")
		}
	}
	_ = os.Remove(winplugProgress(home))
	return reply{"ok": true}
}

func winplugMain(args []string) int {
	fl := flag.NewFlagSet("winplug", flag.ContinueOnError)
	home, _ := os.UserHomeDir()
	fetch := fl.Bool("fetch", false, "download and set up Wine and yabridge")
	add := fl.String("add", "", "install a Windows plugin (installer, .vst3, .clap, .dll or .zip)")
	loader := fl.Bool("loader", false, "print the Wine loader for orOS Bridge (nothing when not set up)")
	prog := fl.String("progress", winplugProgress(home), "progress file (JSON)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *loader {
		if _, ok := winplugInstalled(home); ok {
			fmt.Println(winplugLoader(home))
		}
		return 0
	}
	if !*fetch && *add == "" {
		fmt.Fprintln(os.Stderr, "usage: oros-system winplug --fetch | --add FILE | --loader")
		return 2
	}
	if err := os.MkdirAll(winplugDir(home), 0o700); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	lock, err := lockTake(filepath.Join(winplugDir(home), ".lock"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Windows plugins are already being set up")
		return 1
	}
	defer lock.Close()
	report := progressWriter(*prog)
	step := func(s string, pct int) { report(progress{Step: s, Percent: pct}) }
	if *fetch {
		err = winplugFetch(home, step)
	} else {
		err = winplugAddFile(home, *add, step)
	}
	if err != nil {
		report(progress{Step: "error", Done: true, Error: err.Error()})
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true})
	return 0
}

// winplugGet downloads a pinned file and checks its SHA-256.
func winplugGet(pin winplugPin, to string, pct func(int)) error {
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	h := sha256.New()
	err = claudeGet(pin.URL, pin.Max, io.MultiWriter(f, h), func(n, total int64) {
		if total > 0 {
			pct(int(n * 100 / total))
		}
	})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(to)
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != pin.SHA256 {
		_ = os.Remove(to)
		return fmt.Errorf("%s: wrong SHA-256 %s", pin.Name, got)
	}
	return nil
}

func winplugFetch(home string, step func(string, int)) error {
	dir := winplugDir(home)
	tmp := filepath.Join(dir, "download")
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	wineTar, yabTar := filepath.Join(tmp, "wine.tar.xz"), filepath.Join(tmp, "yabridge.tar.gz")
	if err := winplugGet(winplugWine, wineTar, func(p int) { step("wine", p*80/100) }); err != nil {
		return err
	}
	if err := winplugGet(winplugYabridge, yabTar, func(p int) { step("yabridge", 80+p*5/100) }); err != nil {
		return err
	}
	step("unpack", 86)
	wine := filepath.Join(dir, "wine")
	_ = os.RemoveAll(wine + ".new")
	if err := os.MkdirAll(wine+".new", 0o755); err != nil {
		return err
	}
	if out, err := run("tar", "-xJf", wineTar, "-C", wine+".new", "--strip-components=1", "--no-same-owner"); err != nil {
		return cmdErr("tar", out, err)
	}
	_ = os.RemoveAll(wine)
	if err := os.Rename(wine+".new", wine); err != nil {
		return err
	}
	share := filepath.Dir(yabridgeDir(home))
	if err := os.MkdirAll(share, 0o755); err != nil {
		return err
	}
	_ = os.RemoveAll(yabridgeDir(home))
	if out, err := run("tar", "-xzf", yabTar, "-C", share, "--no-same-owner"); err != nil {
		return cmdErr("tar", out, err)
	}
	step("prefix", 90)
	if out, err := winplugRun(home, winplugLoader(home), "wineboot", "-i"); err != nil {
		return cmdErr("wineboot", out, err)
	}
	_, _ = winplugRun(home, filepath.Join(filepath.Dir(winplugLoader(home)), "wineserver"), "-w")
	step("yabridge", 96)
	ctl := filepath.Join(yabridgeDir(home), "yabridgectl")
	for _, sub := range []string{winplugVST3, winplugCLAP, winplugVST2} {
		d := filepath.Join(winplugPrefix(home), sub)
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
		// yabridgectl refuses a folder it already has: that is fine
		_, _ = winplugRun(home, ctl, "add", d)
	}
	if out, err := winplugRun(home, ctl, "sync"); err != nil {
		return cmdErr("yabridgectl", out, err)
	}
	b, _ := json.Marshal(winplugApp{Wine: winplugWine.Name, Yabridge: winplugYabridge.Name})
	return os.WriteFile(filepath.Join(dir, "app.json"), b, 0o644)
}

// winplugDest is where a loose plugin file goes in the prefix.
func winplugDest(home, name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".vst3":
		return filepath.Join(winplugPrefix(home), winplugVST3), true
	case ".clap":
		return filepath.Join(winplugPrefix(home), winplugCLAP), true
	case ".dll":
		return filepath.Join(winplugPrefix(home), winplugVST2), true
	}
	return "", false
}

func winplugAddFile(home, path string, step func(string, int)) error {
	if _, ok := winplugInstalled(home); !ok {
		return errors.New("Windows plugins are not set up")
	}
	step("add", 10)
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".exe":
		// the installer's window shows over orOS; it returns when it ends
		if out, err := winplugRun(home, winplugLoader(home), path); err != nil {
			return cmdErr("installer", out, err)
		}
	case ".msi":
		if out, err := winplugRun(home, winplugLoader(home), "msiexec", "/i", path); err != nil {
			return cmdErr("installer", out, err)
		}
	case ".zip":
		n, err := winplugUnzip(home, path)
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("the .zip holds no .vst3, .clap or .dll")
		}
	default:
		dest, ok := winplugDest(home, path)
		if !ok {
			return errors.New("not a Windows plugin")
		}
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
		if out, err := run("cp", "-a", path, dest+"/"); err != nil {
			return cmdErr("cp", out, err)
		}
	}
	_, _ = winplugRun(home, filepath.Join(filepath.Dir(winplugLoader(home)), "wineserver"), "-w")
	step("yabridge", 90)
	if out, err := winplugRun(home, filepath.Join(yabridgeDir(home), "yabridgectl"), "sync"); err != nil {
		return cmdErr("yabridgectl", out, err)
	}
	return nil
}

// winplugUnzip copies the plugins in a .zip (.vst3 bundles with all their
// files, .clap and .dll files) to their folders; nothing outside them.
func winplugUnzip(home, path string) (int, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	n := 0
	seen := map[string]bool{}
	for _, f := range z.File {
		name := filepath.ToSlash(filepath.Clean(f.Name))
		if strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") || strings.Contains(name, "/../") || name == ".." {
			continue
		}
		parts := strings.Split(name, "/")
		// the part of the path that is the plugin (a .vst3 bundle may be
		// a folder deep in the zip)
		at := -1
		for i, p := range parts {
			e := strings.ToLower(filepath.Ext(p))
			if e == ".vst3" || ((e == ".clap" || e == ".dll") && i == len(parts)-1) {
				at = i
				break
			}
		}
		if at < 0 || f.FileInfo().IsDir() || f.Mode()&os.ModeSymlink != 0 {
			continue
		}
		dest, _ := winplugDest(home, parts[at])
		out := filepath.Join(append([]string{dest}, parts[at:]...)...)
		if !strings.HasPrefix(out, dest+string(os.PathSeparator)) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return n, err
		}
		r, err := f.Open()
		if err != nil {
			return n, err
		}
		w, err := os.Create(out)
		if err != nil {
			r.Close()
			return n, err
		}
		_, err = io.Copy(w, io.LimitReader(r, 2<<30))
		r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return n, err
		}
		top := strings.Join(parts[:at+1], "/")
		if !seen[top] {
			seen[top] = true
			n++
		}
	}
	return n, nil
}
