package main

// REAPER in one click (wave R1, Chris 2026-12-08: «ας έχω μια εναλλακτική,
// ειδικά για τα windows vst»). orOS Studio stays the main place to work;
// REAPER is the alternative, with the same plugins and NULL JSFX.
//
//   - "REAPER" (System panel, also a builtin of the software center):
//     "oros-system reaper --fetch" reads the newest Linux x86_64 build's
//     address from reaper.fm's download page (only a reaper.fm/files/
//     address is taken), downloads it (Cockos publishes no checksums; the
//     download is over HTTPS from reaper.fm only, as when a person
//     downloads it), checks that it holds REAPER's program and unpacks it
//     into ~/.local/share/oros-reaper. It runs from there, on the
//     persistence partition, like the other programs from the panel.
//   - NULL JSFX (the newest release of koulaxizis/null-jsfx, its
//     NULL-JSFX-JSFX.zip checked against the SHA-256 GitHub gives for it)
//     goes into REAPER's resource folder: null_jsfx into Effects, the FX
//     chains into FXChains, its Noto Sans fonts into ~/.local/share/fonts.
//     Every install and update replaces null_jsfx whole; nothing else of
//     the person's REAPER folder is touched.
//   - Plugins: REAPER's default Linux paths already take ~/.vst, ~/.vst3
//     and ~/.clap, so the Windows plugins from winplug.go (yabridge's
//     ~/.vst/yabridge, ~/.vst3/yabridge, ~/.clap/yabridge) show without a
//     setting. Sound: REAPER's ALSA or JACK both end in PipeWire
//     (pipewire-alsa, pipewire-jack), so the Low latency switch (audio.go)
//     sets REAPER's buffer too.
//   - "reaper.open" starts it over orOS; when it closes orOS takes the
//     whole screen again (as Claude desktop, claude.go).

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const (
	reaperPage    = "https://www.reaper.fm/download.php"
	reaperNeedMB  = 1024
	nullJSFXAPI   = "https://api.github.com/repos/koulaxizis/null-jsfx/releases/latest"
	nullJSFXAsset = "NULL-JSFX-JSFX.zip"
)

var (
	// the Linux x86_64 build's link on the download page
	reaperLinkRe = regexp.MustCompile(`(?:https://www\.reaper\.fm/)?files/(\d+)\.x/reaper(\d+)_linux_x86_64\.tar\.xz`)
	// tests point these elsewhere
	reaperPageURL = reaperPage
	nullJSFXURL   = nullJSFXAPI
	reaperGet     = claudeGet
	// GitHub (NULL JSFX): only GitHub's hosts, OROS_GITHUB_TOKEN in CI
	nullGet = protonGet
)

func reaperDir(home string) string      { return filepath.Join(home, ".local", "share", "oros-reaper") }
func reaperBin(home string) string      { return filepath.Join(reaperDir(home), "REAPER", "reaper") }
func reaperProgress(home string) string { return filepath.Join(home, "oros", "data", "reaper.json") }
func reaperBusy(home string) bool {
	return lockBusy(filepath.Join(home, ".local", "share", ".oros-reaper.lock"))
}

// reaperResource is REAPER's resource folder on Linux.
func reaperResource(home string) string { return filepath.Join(home, ".config", "REAPER") }

type reaperApp struct {
	Version  string `json:"version"`
	NullJSFX string `json:"nullJSFX"`
}

func reaperInstalled(home string) (reaperApp, bool) {
	var a reaperApp
	b, err := os.ReadFile(filepath.Join(reaperDir(home), "app.json"))
	if err != nil || json.Unmarshal(b, &a) != nil {
		return a, false
	}
	if _, err := os.Stat(reaperBin(home)); err != nil {
		return a, false
	}
	return a, true
}

// reaperLink finds the Linux x86_64 tarball on the download page and
// returns its address on reaper.fm and its version ("7.55").
func reaperLink(page string) (string, string, error) {
	m := reaperLinkRe.FindStringSubmatch(page)
	if m == nil {
		return "", "", errors.New("no Linux x86_64 build on REAPER's download page")
	}
	major, digits := m[1], m[2]
	if !strings.HasPrefix(digits, major) || len(digits) <= len(major) {
		return "", "", fmt.Errorf("unexpected REAPER file name %q", m[0])
	}
	u := "https://www.reaper.fm/files/" + major + ".x/reaper" + digits + "_linux_x86_64.tar.xz"
	return u, major + "." + digits[len(major):], nil
}

func reaperStatus() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	r := readProgress(reaperProgress(home))
	r["running"] = reaperBusy(home)
	a, ok := reaperInstalled(home)
	r["installed"] = ok
	r["persistent"] = persistenceTarget() != ""
	r["mb"] = 250
	if ok {
		r["version"] = a.Version
		r["nullJSFX"] = a.NullJSFX
	}
	return r
}

func reaperInstall() reply {
	if persistenceTarget() == "" {
		return reply{"ok": false, "error": "no persistence"}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if reaperBusy(home) {
		return reply{"ok": true, "running": true}
	}
	if mb := freeMB(home); mb >= 0 && mb < reaperNeedMB {
		return reply{"ok": false, "error": "no space", "needMB": reaperNeedMB}
	}
	_ = os.Remove(reaperProgress(home))
	cmd := exec.Command(selfPath(), "reaper", "--fetch")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("reaper.log"); f != nil {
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

// reaperShell: $1 is REAPER, $2 oros-system. orOS takes the whole screen
// again when REAPER ends.
const reaperShell = `"$1"; "$2" windows --fill; exit 0`

func reaperOpen() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if _, ok := reaperInstalled(home); !ok {
		return reply{"ok": false, "error": "REAPER is not installed"}
	}
	cmd := exec.Command("/bin/sh", "-c", reaperShell, "oros-reaper", reaperBin(home), selfPath())
	cmd.Dir = home
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("reaper-run.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true, "started": true}
}

// reaperRemove deletes the program. REAPER's settings, projects and
// NULL JSFX in ~/.config/REAPER stay, as after uninstalling any program.
func reaperRemove() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if reaperBusy(home) {
		return reply{"ok": false, "error": "REAPER is being downloaded"}
	}
	if err := os.RemoveAll(reaperDir(home)); err != nil {
		return fail(err, "")
	}
	_ = os.Remove(reaperProgress(home))
	return reply{"ok": true}
}

func reaperMain(args []string) int {
	fl := flag.NewFlagSet("reaper", flag.ContinueOnError)
	home, _ := os.UserHomeDir()
	fetch := fl.Bool("fetch", false, "download REAPER and NULL JSFX")
	prog := fl.String("progress", reaperProgress(home), "progress file (JSON)")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if !*fetch {
		fmt.Fprintln(os.Stderr, "usage: oros-system reaper --fetch")
		return 2
	}
	if err := os.MkdirAll(filepath.Join(home, ".local", "share"), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	lock, err := lockTake(filepath.Join(home, ".local", "share", ".oros-reaper.lock"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "REAPER is already being downloaded")
		return 1
	}
	defer lock.Close()
	report := progressWriter(*prog)
	step := func(s string, pct int) { report(progress{Step: s, Percent: pct}) }
	if err := reaperFetch(home, step); err != nil {
		report(progress{Step: "error", Done: true, Error: err.Error()})
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true})
	return 0
}

func reaperFetch(home string, step func(string, int)) error {
	step("page", 1)
	var page strings.Builder
	if err := reaperGet(reaperPageURL, 2<<20, &page, nil); err != nil {
		return err
	}
	link, version, err := reaperLink(page.String())
	if err != nil {
		return err
	}
	if u, err := url.Parse(link); err != nil || u.Host != "www.reaper.fm" || u.Scheme != "https" {
		return fmt.Errorf("not a reaper.fm address: %s", link)
	}
	dir := reaperDir(home)
	tmp := dir + ".download"
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	tarball := filepath.Join(tmp, "reaper.tar.xz")
	f, err := os.Create(tarball)
	if err != nil {
		return err
	}
	err = reaperGet(link, 400<<20, f, func(n, total int64) {
		if total > 0 {
			step("reaper", 2+int(n*80/total))
		}
	})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	step("unpack", 84)
	un := filepath.Join(tmp, "unpacked")
	if err := os.MkdirAll(un, 0o755); err != nil {
		return err
	}
	// the tarball holds reaper_linux_x86_64/REAPER/...
	if out, err := run("tar", "-xJf", tarball, "-C", un, "--strip-components=1", "--no-same-owner"); err != nil {
		return cmdErr("tar", out, err)
	}
	if fi, err := os.Stat(filepath.Join(un, "REAPER", "reaper")); err != nil || fi.IsDir() || fi.Mode()&0o111 == 0 {
		return errors.New("the download holds no REAPER program")
	}
	_ = os.Remove(filepath.Join(un, "install-reaper.sh"))
	_ = os.RemoveAll(dir + ".old")
	if _, err := os.Stat(dir); err == nil {
		if err := os.Rename(dir, dir+".old"); err != nil {
			return err
		}
	}
	if err := os.Rename(un, dir); err != nil {
		_ = os.Rename(dir+".old", dir)
		return err
	}
	_ = os.RemoveAll(dir + ".old")
	step("null", 90)
	nj, err := installNullJSFX(home, tmp)
	if err != nil {
		// REAPER itself works; the panel shows the error and Update tries again
		logf("reaper: NULL JSFX: %v", err)
	}
	b, _ := json.Marshal(reaperApp{Version: version, NullJSFX: nj})
	if err := os.WriteFile(filepath.Join(dir, "app.json"), b, 0o644); err != nil {
		return err
	}
	if err != nil {
		return fmt.Errorf("REAPER %s is ready; NULL JSFX: %v", version, err)
	}
	return nil
}

// installNullJSFX puts the newest NULL JSFX release into REAPER's
// resource folder and returns its version.
func installNullJSFX(home, tmp string) (string, error) {
	var api strings.Builder
	if err := nullGet(nullJSFXURL, 4<<20, &api, nil); err != nil {
		return "", err
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal([]byte(api.String()), &rel); err != nil {
		return "", err
	}
	var link, sum string
	for _, a := range rel.Assets {
		if a.Name == nullJSFXAsset {
			link, sum = a.URL, strings.TrimPrefix(a.Digest, "sha256:")
		}
	}
	if link == "" || len(sum) != 64 {
		return "", errors.New("no " + nullJSFXAsset + " with a SHA-256 in the newest release")
	}
	if u, err := url.Parse(link); err != nil || u.Scheme != "https" || u.Host != "github.com" ||
		!strings.HasPrefix(u.Path, "/koulaxizis/null-jsfx/releases/download/") {
		return "", fmt.Errorf("unexpected address %s", link)
	}
	zp := filepath.Join(tmp, nullJSFXAsset)
	f, err := os.Create(zp)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	err = nullGet(link, 64<<20, io.MultiWriter(f, h), nil)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return "", fmt.Errorf("%s: wrong SHA-256 %s", nullJSFXAsset, got)
	}
	if err := unpackNullJSFX(home, zp); err != nil {
		return "", err
	}
	return rel.Tag, nil
}

// unpackNullJSFX copies null_jsfx (whole, replacing the old one), the FX
// chains and the fonts from the release zip. Only those folders, only
// regular files, nothing outside them.
func unpackNullJSFX(home, zp string) error {
	z, err := zip.OpenReader(zp)
	if err != nil {
		return err
	}
	defer z.Close()
	res := reaperResource(home)
	effects := filepath.Join(res, "Effects")
	if err := os.MkdirAll(effects, 0o755); err != nil {
		return err
	}
	newJS := filepath.Join(effects, ".null_jsfx.new")
	_ = os.RemoveAll(newJS)
	targets := map[string]string{
		"null_jsfx": newJS,
		"FXChains":  filepath.Join(res, "FXChains"),
		"fonts":     filepath.Join(home, ".local", "share", "fonts", "NULL JSFX"),
	}
	n := 0
	for _, f := range z.File {
		name := filepath.ToSlash(filepath.Clean(f.Name))
		parts := strings.Split(name, "/")
		// NULL-JSFX-JSFX/<folder>/...
		if len(parts) < 3 || f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		base, ok := targets[parts[1]]
		if !ok {
			continue
		}
		rest := parts[2:]
		bad := false
		for _, p := range rest {
			if p == ".." || p == "" || p == "." {
				bad = true
			}
		}
		if bad {
			continue
		}
		out := filepath.Join(append([]string{base}, rest...)...)
		if !strings.HasPrefix(out, base+string(os.PathSeparator)) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(out)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, io.LimitReader(r, 64<<20))
		r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		if parts[1] == "null_jsfx" {
			n++
		}
	}
	if n == 0 {
		_ = os.RemoveAll(newJS)
		return errors.New("the zip holds no null_jsfx folder")
	}
	old := filepath.Join(effects, "null_jsfx")
	_ = os.RemoveAll(old)
	return os.Rename(newJS, old)
}
