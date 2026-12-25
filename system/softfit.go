package main

// SIZE-1 (USB beta.20 laptop test, Chris 2026-12-25 «Εγκρίνω όλες τις
// διορθώσεις»): the catalog's sizes are the program alone, and 13 programs
// listed at 6.7 GB took about 19 GB with the runtimes Flathub brought with
// them (KDE, GNOME, GL), so the disk reached 98 %. Before an install the
// real size is asked from Flathub (flatpak remote-info: the program's
// installed size, plus its runtime's when that is not here yet, plus a
// share for the translations and graphics extensions that come along), and
// an install that would leave less than the reserve free is refused, with
// the numbers. Offline, the catalog's size is used as before.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// errNoSpace is an install that does not fit; soft --install writes it into
// the progress file with its numbers, so the page says it in its language.
type errNoSpace struct{ need, free int64 }

func (e errNoSpace) Error() string {
	return fmt.Sprintf("no space: about %d MB needed, %d MB free", e.need, e.free)
}

// flatpakInfo is what remote-info says about one ref.
type flatpakInfo struct {
	InstalledMB int64
	Runtime     string // "org.kde.Platform/x86_64/6.8"
}

var flatpakSizeRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)\s*(bytes|byte|kB|KB|MB|GB|TB)$`)

// flatpakSizeMB reads flatpak's sizes ("1.2 GB", "400.1 MB", "512 bytes";
// GLib's decimal units), rounded up to whole MB.
func flatpakSizeMB(s string) (int64, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\u00a0", " ")
	m := flatpakSizeRe.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	mul := map[string]float64{"bytes": 1e-6, "byte": 1e-6, "kB": 1e-3, "KB": 1e-3, "MB": 1, "GB": 1e3, "TB": 1e6}[m[2]]
	mb := n * mul
	if mb > 0 && mb < 1 {
		mb = 1
	}
	return int64(mb + 0.999), true
}

// parseRemoteInfo reads "flatpak remote-info" (LC_ALL=C).
func parseRemoteInfo(out string) (flatpakInfo, bool) {
	var fi flatpakInfo
	ok := false
	for _, l := range strings.Split(out, "\n") {
		k, v, found := strings.Cut(strings.TrimSpace(l), ":")
		if !found {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "Installed":
			if mb, good := flatpakSizeMB(v); good {
				fi.InstalledMB, ok = mb, true
			}
		case "Runtime":
			fi.Runtime = v
		}
	}
	return fi, ok
}

// flatpakRemoteInfo asks Flathub about a ref.
var flatpakRemoteInfo = func(ref string) (flatpakInfo, error) {
	cmd := exec.Command(flatpakBin, "--user", "remote-info", "flathub", ref)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, err := cmd.CombinedOutput()
	if err != nil {
		return flatpakInfo{}, fmt.Errorf("flatpak remote-info %s: %v: %s", ref, err, lastLine(string(b)))
	}
	fi, ok := parseRemoteInfo(string(b))
	if !ok {
		return fi, errors.New("flatpak remote-info: no size")
	}
	return fi, nil
}

// flatpakHas says whether a ref ("runtime/org.kde.Platform/x86_64/6.8") is
// installed in either installation.
var flatpakHas = func(ref string) bool {
	return exec.Command(flatpakBin, "info", ref).Run() == nil
}

// flatpakExtraShare is what comes with a program besides it and its
// runtime (translations, GL drivers, themes): a sixth more.
const flatpakExtraShare = 6

// flatpakNeedMB is what installing ref takes on the disk now.
func flatpakNeedMB(ref string) (int64, error) {
	app, err := flatpakRemoteInfo(ref)
	if err != nil {
		return 0, err
	}
	need := app.InstalledMB
	if rt := app.Runtime; rt != "" && !flatpakHas("runtime/"+rt) {
		r, err := flatpakRemoteInfo("runtime/" + rt)
		if err != nil {
			return 0, err
		}
		need += r.InstalledMB
	}
	return need + need/flatpakExtraShare, nil
}

// diskTotalMB is the size of the filesystem that holds dir; -1 when unknown.
func diskTotalMB(dir string) int64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return -1
	}
	return int64(st.Blocks) * int64(st.Bsize) >> 20
}

// softReserveMB is what an install must leave free: a twentieth of the
// disk, at least 1 GB and at most 4 GB (a full disk stops orOS saving).
func softReserveMB(home string) int64 {
	r := diskTotalMB(home) / 20
	if r < 1024 {
		r = 1024
	}
	if r > 4096 {
		r = 4096
	}
	return r
}

// softInstallRef is the ref flatpak installs and remote-info asks about
// for a catalog id: a tool from Flathub may name a branch (QGIS has two,
// and flatpak refused to pick one by itself: "Similar refs found").
func softInstallRef(c catalog, id string) (string, bool) {
	if _, ok := c.item(id, "flatpak"); ok {
		return id, true
	}
	if t, ok := c.item(id, "tool"); ok {
		if v := linuxVia(t); v != nil && v.Via == "flatpak" {
			return flatpakRef(v), true
		}
	}
	return "", false
}

// flatpakRef is a Flathub tool's ref with its branch ("org.qgis.qgis//stable").
func flatpakRef(v *catVia) string {
	if v.Branch == "" {
		return v.Ref
	}
	return v.Ref + "//" + v.Branch
}

// softFits is the check before an install: nil when it fits or the real
// size cannot be asked (offline: the catalog's size was checked already).
func softFits(home, ref string) (need int64, err error) {
	need, err = flatpakNeedMB(ref)
	if err != nil {
		return 0, nil
	}
	free := freeMB(home)
	if free >= 0 && free < need+softReserveMB(home) {
		return need, errNoSpace{need + softReserveMB(home), free}
	}
	return need, nil
}

// softNeed is "soft.need": the real size of a program before the page asks
// whether to install it.
func softNeed(id string) reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	c, err := loadCatalog()
	if err != nil {
		return fail(err, "")
	}
	ref, ok := softInstallRef(c, id)
	if !ok {
		return reply{"ok": false, "error": "not in the catalog"}
	}
	if err := flathubRemote(); err != nil {
		return fail(err, "")
	}
	need, err := flatpakNeedMB(ref)
	if err != nil {
		return reply{"ok": false, "error": "offline"}
	}
	free := freeMB(home)
	reserve := softReserveMB(home)
	return reply{"ok": true, "needMB": need, "freeMB": free, "reserveMB": reserve, "fits": free < 0 || free >= need+reserve}
}

// programSetup (beta.20 laptop test) is what a few Flathub programs get
// once installed, fixed here and never taken from the catalog, applied
// after the install and again at every session start (flatpak override is
// the same each time; a settings file is written only when the program has
// none yet, so a choice the person made later stays):
//   - PrusaSlicer asked at its first start about the SSL certificate store:
//     SSL_CERT_FILE names the runtime's own bundle.
//   - DisplayCAL looked for updates on the internet at every start: off
//     (offline-first); its own menu still checks when asked.
//   - Kiwix Desktop may read and add to orOS's library folder (LIB-1),
//     outside the folders orOS Drive mirrors.
type programFix struct {
	override []string
	seedFile string // under ~/.var/app/<id>/
	seed     string
}

var programFixes = map[string]programFix{
	"com.prusa3d.PrusaSlicer":   {override: []string{"--env=SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt"}},
	"net.displaycal.DisplayCAL": {seedFile: "config/DisplayCAL/DisplayCAL.ini", seed: "[Default]\nupdate_check = 0\n"},
	"org.kiwix.desktop":         {override: []string{"--filesystem=~/" + libraryRel + ":create"}},
}

// programSetupOne applies one program's fixes.
func programSetupOne(home, id string) error {
	f, ok := programFixes[id]
	if !ok {
		return nil
	}
	if len(f.override) > 0 {
		args := append([]string{"--user", "override"}, f.override...)
		if out, err := run(flatpakBin, append(args, id)...); err != nil {
			return cmdErrIf("flatpak override", out, err)
		}
	}
	if f.seedFile != "" {
		p := filepath.Join(home, ".var", "app", id, f.seedFile)
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
				return err
			}
			fh, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if err != nil {
				return err
			}
			_, err = fh.WriteString(f.seed)
			if cerr := fh.Close(); err == nil {
				err = cerr
			}
			return err
		}
	}
	return nil
}

// programSetup (session start) applies the fixes of the programs installed.
func programSetup(home string, installed map[string]string) {
	for id := range programFixes {
		if _, ok := installed[id]; !ok {
			continue
		}
		if err := programSetupOne(home, id); err != nil {
			logf("soft: setting up %s: %v", id, err)
		}
	}
}
