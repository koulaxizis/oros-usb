package main

// Local tools in the Software Center (SC-4, Chris 2026-12-21: «Software
// Center επιλογή για όλα αυτά τα εργαλεία όταν μπορούν να εγκατασταθούν
// τοπικά», study proposal 10 «Ναι, με κλειστή λίστα»; plan
// /mnt/project-files/software-center/sc4-plan.md).
//
// A "tool" is a program that orOS's apps call through orOS Bridge (a closed
// list of named actions in the bridge, never a free command), not one the
// person opens. Its catalog entry says how it comes on each platform:
//
//   - linux "image":   the image carries it (Debian package); nothing to install.
//   - linux "flatpak": from Flathub into the home folder, like the programs.
//   - linux "archive": a GitHub release's archive, pinned at build time by
//     scripts/tools.sh (/opt/oros/tools.json: address and SHA-256), unpacked
//     into ~/.local/share/oros-tools/<id> on the persistence partition.
//   - windows "winget" / "archive": orOS Bridge on Windows (SC-4b) reads
//     the same entry; oros-system only checks it.
//
// usedBy names the orOS apps and the bridge actions that use a tool, guide
// the orOS help topic that explains it (help/topics/<guide>.*.txt).

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type catVia struct {
	Via string `json:"via"`
	// Ref: the Flathub app id, the winget package id, or the GitHub
	// "owner/repo" whose newest release brings the archive.
	Ref string `json:"ref,omitempty"`
	// Bin: the program, in the PATH ("image") or inside the archive.
	Bin string `json:"bin,omitempty"`
	// Asset: the archive's file name in the release, as a regular
	// expression (scripts/tools.sh picks the one that matches).
	Asset string `json:"asset,omitempty"`
	// Strip: leading folders the archive's paths lose when unpacked.
	Strip int `json:"strip,omitempty"`
	// Branch: a Flathub app's branch when it has more than one (QGIS:
	// stable and lts); without it flatpak refused to choose ("Similar refs
	// found for org.qgis.qgis in flathub", beta.20 laptop test).
	Branch string `json:"branch,omitempty"`
}

type catInstall struct {
	Linux   *catVia `json:"linux,omitempty"`
	Windows *catVia `json:"windows,omitempty"`
}

// catUse is one orOS app that calls a tool, the bridge action it calls and
// the app's name in each language (shown on the card).
type catUse struct {
	App    string  `json:"app"`
	Action string  `json:"action"`
	Name   catText `json:"name"`
}

// toolPin is what scripts/tools.sh wrote for an archive tool.
type toolPin struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
}

var (
	toolsPinFile = "/opt/oros/tools.json"
	toolGet      = claudeGet

	toolIDRe        = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)
	toolActionRe    = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)
	toolGuideRe     = regexp.MustCompile(`^tool-[a-z0-9-]{2,40}$`)
	toolBinRe       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*(/[A-Za-z0-9][A-Za-z0-9._+-]*)*$`)
	toolRepoRe      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
	wingetIDRe      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9+_-]+)+$`)
	toolHexRe       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	flatpakBranchRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)
)

// validVia checks one platform's way in; windows has no "image" or
// "flatpak", linux no "winget".
func validVia(v *catVia, windows bool) bool {
	if v == nil {
		return true
	}
	switch v.Via {
	case "image":
		return !windows && toolBinRe.MatchString(v.Bin) && !strings.Contains(v.Bin, "/")
	case "flatpak":
		return !windows && flatpakIDRe.MatchString(v.Ref) && (v.Branch == "" || flatpakBranchRe.MatchString(v.Branch))
	case "winget":
		return windows && wingetIDRe.MatchString(v.Ref)
	case "archive":
		if !toolRepoRe.MatchString(v.Ref) || !toolBinRe.MatchString(v.Bin) || v.Strip < 0 || v.Strip > 3 || v.Asset == "" {
			return false
		}
		_, err := regexp.Compile(v.Asset)
		return err == nil
	}
	return false
}

// validTool is a "tool" entry's own checks (parseCatalog does the common
// ones).
func validTool(it catItem) bool {
	if !toolIDRe.MatchString(it.ID) || it.Licence == "" || it.Install == nil {
		return false
	}
	if it.Install.Linux == nil && it.Install.Windows == nil {
		return false
	}
	if !validVia(it.Install.Linux, false) || !validVia(it.Install.Windows, true) {
		return false
	}
	if it.Guide != "" && !toolGuideRe.MatchString(it.Guide) {
		return false
	}
	if len(it.UsedBy) > 8 || (it.Extra && len(it.UsedBy) > 0) {
		return false
	}
	for _, u := range it.UsedBy {
		if !orosAppRe.MatchString(u.App) || !toolActionRe.MatchString(u.Action) || u.Name["en"] == "" {
			return false
		}
	}
	return true
}

// linuxVia is how a tool comes here; nil when the catalog offers it on
// Windows only.
func linuxVia(it catItem) *catVia {
	if it.Kind != "tool" || it.Install == nil {
		return nil
	}
	return it.Install.Linux
}

func toolsDir(home string) string       { return filepath.Join(home, ".local", "share", "oros-tools") }
func toolDir(home, id string) string    { return filepath.Join(toolsDir(home), id) }
func toolMarker(home, id string) string { return filepath.Join(toolDir(home, id), ".oros-tool.json") }
func readToolPins() (map[string]toolPin, error) {
	b, err := os.ReadFile(toolsPinFile)
	if err != nil {
		return nil, err
	}
	pins := map[string]toolPin{}
	return pins, json.Unmarshal(b, &pins)
}

// toolState says whether a tool is here, its version when known, and for
// an archive whether the image pins a newer one.
func toolState(home string, it catItem, fl map[string]string, pins map[string]toolPin) (installed bool, version string, outdated bool) {
	v := linuxVia(it)
	if v == nil {
		return false, "", false
	}
	switch v.Via {
	case "image":
		_, err := exec.LookPath(v.Bin)
		return err == nil, "", false
	case "flatpak":
		version, installed = fl[v.Ref]
		return installed, version, false
	case "archive":
		b, err := os.ReadFile(toolMarker(home, it.ID))
		if err != nil {
			return false, "", false
		}
		var have toolPin
		if json.Unmarshal(b, &have) != nil {
			return false, "", false
		}
		if _, err := os.Stat(filepath.Join(toolDir(home, it.ID), filepath.FromSlash(v.Bin))); err != nil {
			return false, "", false
		}
		if p, ok := pins[it.ID]; ok && p.SHA256 != have.SHA256 {
			outdated = true
		}
		return true, have.Version, outdated
	}
	return false, "", false
}

// toolPinFor checks the image's pin for an archive tool: a GitHub release
// download of the catalog's repository, an asset name the catalog allows
// and a SHA-256.
func toolPinFor(it catItem, pins map[string]toolPin) (toolPin, error) {
	v := linuxVia(it)
	p, ok := pins[it.ID]
	if v == nil || v.Via != "archive" || !ok {
		return p, errors.New("this system has no download for " + it.ID)
	}
	u, err := url.Parse(p.URL)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" ||
		!strings.HasPrefix(u.Path, "/"+v.Ref+"/releases/download/") || !toolHexRe.MatchString(p.SHA256) {
		return p, fmt.Errorf("unexpected download for %s: %s", it.ID, p.URL)
	}
	if ok, _ := regexp.MatchString(v.Asset, filepath.Base(u.Path)); !ok {
		return p, fmt.Errorf("unexpected file for %s: %s", it.ID, filepath.Base(u.Path))
	}
	return p, nil
}

// toolFetch downloads an archive tool, keeps it only when its SHA-256
// matches the pin, unpacks it beside the old copy and swaps them.
func toolFetch(home string, it catItem, pin toolPin, step func(string, int)) error {
	v := linuxVia(it)
	if err := os.MkdirAll(toolsDir(home), 0o755); err != nil {
		return err
	}
	dir := toolDir(home, it.ID)
	tmp := dir + ".download"
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o700); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	name := filepath.Base(pin.URL)
	file := filepath.Join(tmp, "archive")
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	h := sha256.New()
	err = toolGet(pin.URL, 2<<30, io.MultiWriter(f, h), func(n, total int64) {
		if total > 0 {
			step("download", 2+int(n*85/total))
		}
	})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != pin.SHA256 {
		return fmt.Errorf("%s: wrong SHA-256 %s", name, got)
	}
	step("unpack", 90)
	un := filepath.Join(tmp, "unpacked")
	if err := os.MkdirAll(un, 0o755); err != nil {
		return err
	}
	switch {
	case strings.HasSuffix(name, ".zip"):
		err = unzipStrip(file, un, v.Strip)
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"), strings.HasSuffix(name, ".tar.xz"):
		var out string
		// GNU tar keeps paths inside the folder (no "..", no absolute names).
		out, err = run("tar", "-xf", file, "-C", un, fmt.Sprintf("--strip-components=%d", v.Strip), "--no-same-owner", "--no-same-permissions")
		if err != nil {
			err = cmdErr("tar", out, err)
		}
	default:
		err = fmt.Errorf("%s: not an archive orOS unpacks", name)
	}
	if err != nil {
		return err
	}
	bin := filepath.Join(un, filepath.FromSlash(v.Bin))
	if _, err := os.Lstat(bin); err != nil {
		// an archive that keeps everything in one folder of its own
		if ents, _ := os.ReadDir(un); len(ents) == 1 && ents[0].IsDir() {
			un = filepath.Join(un, ents[0].Name())
			bin = filepath.Join(un, filepath.FromSlash(v.Bin))
		}
	}
	fi, err := os.Lstat(bin)
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("the download holds no %s", v.Bin)
	}
	if err := os.Chmod(bin, 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(pin)
	if err := os.WriteFile(filepath.Join(un, ".oros-tool.json"), b, 0o644); err != nil {
		return err
	}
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
	return os.RemoveAll(dir + ".old")
}

// unzipStrip unpacks only regular files and folders, inside dst, with
// strip leading folders taken off (a zip keeps no Unix modes we trust:
// files come 0644, the tool's program is made runnable afterwards).
func unzipStrip(zp, dst string, strip int) error {
	z, err := zip.OpenReader(zp)
	if err != nil {
		return err
	}
	defer z.Close()
	n := 0
	for _, f := range z.File {
		parts := strings.Split(strings.Trim(filepath.ToSlash(f.Name), "/"), "/")
		if len(parts) <= strip {
			continue
		}
		parts = parts[strip:]
		for _, p := range parts {
			if p == "" || p == "." || p == ".." {
				return fmt.Errorf("bad name in the archive: %s", f.Name)
			}
		}
		out := filepath.Join(append([]string{dst}, parts...)...)
		if !strings.HasPrefix(out, dst+string(os.PathSeparator)) {
			return fmt.Errorf("bad name in the archive: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(out, 0o755); err != nil {
				return err
			}
			continue
		}
		if !f.Mode().IsRegular() {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, io.LimitReader(r, 4<<30))
		r.Close()
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("the archive is empty")
	}
	return nil
}

// toolRun is soft --install / --remove for a tool; update refreshes the
// archives whose pin changed (a new system brought a newer one).
func toolRun(home, action string, it catItem, report func(string, int)) error {
	v := linuxVia(it)
	if v == nil {
		return errors.New("not offered on this system")
	}
	switch v.Via {
	case "image":
		return errors.New("part of this system")
	case "flatpak":
		if action == "remove" {
			if err := flatpakRun(report, "uninstall", v.Ref); err != nil {
				return err
			}
			return flatpakRun(func(string, int) {}, "uninstall", "--unused")
		}
		report("remote", 1)
		if err := flathubRemote(); err != nil {
			return err
		}
		if _, err := softFits(home, flatpakRef(v)); err != nil {
			return err
		}
		if err := flatpakRun(report, "install", "flathub", flatpakRef(v)); err != nil {
			return err
		}
		return programSetupOne(home, v.Ref)
	case "archive":
		if action == "remove" {
			return os.RemoveAll(toolDir(home, it.ID))
		}
		pins, err := readToolPins()
		if err != nil {
			return err
		}
		pin, err := toolPinFor(it, pins)
		if err != nil {
			return err
		}
		return toolFetch(home, it, pin, report)
	}
	return errors.New("not offered on this system")
}

// toolUpdates brings the archive tools whose pin changed up to date
// (soft --update, after Flathub's own update).
func toolUpdates(home string, c catalog, report func(string, int)) error {
	pins, err := readToolPins()
	if err != nil {
		return nil // an image without archive tools
	}
	var errs []string
	for _, it := range c.Items {
		if v := linuxVia(it); v == nil || v.Via != "archive" {
			continue
		}
		if ok, _, outdated := toolState(home, it, nil, pins); !ok || !outdated {
			continue
		}
		pin, err := toolPinFor(it, pins)
		if err == nil {
			err = toolFetch(home, it, pin, report)
		}
		if err != nil {
			errs = append(errs, it.ID+": "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// selftestTools (boot test): every tool the image carries is in the PATH,
// and every archive tool has a pin this code accepts.
func selftestTools(c catalog, check func(string, error)) {
	pins, perr := readToolPins()
	for _, it := range c.Items {
		v := linuxVia(it)
		if v == nil {
			continue
		}
		switch v.Via {
		case "image":
			_, err := exec.LookPath(v.Bin)
			check("tool "+it.ID+" ("+v.Bin+")", err)
		case "archive":
			err := perr
			if err == nil {
				_, err = toolPinFor(it, pins)
			}
			check("tool "+it.ID+" download pin", err)
		}
	}
}
