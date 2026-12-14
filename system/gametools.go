package main

// Game tools (gap list item 12, K10, Chris 2026-12-14): MangoHud (the
// frames-per-second and temperatures overlay) and gamescope (Valve's
// game compositor: a game at a lower resolution scaled up, frame limits,
// HDR) for the games of the software center. Those games run in Flatpak
// (Steam, Heroic, Lutris, Bottles, itch), where tools of the system do
// not reach, so both come as Flathub's Vulkan layer extensions
// (org.freedesktop.Platform.VulkanLayer.*), in the branch each installed
// game app asks for in its own metadata. The Flathub filter (soft.go)
// already allows extensions; nothing else is fetched.
//
// "Overlay in every game" sets MANGOHUD=1 for the installed game apps
// (flatpak override --user), off unsets it. In Steam, gamescope is used
// per game with the launch option "gamescope -f -- %command%".
//
// System gamescope for console mode (console.go) comes from Debian's
// trixie-backports in the image (config/hooks/normal/9100-gamescope).

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

var gameLayers = []string{
	"org.freedesktop.Platform.VulkanLayer.MangoHud",
	"org.freedesktop.Platform.VulkanLayer.gamescope",
}

const gameLayerPoint = "org.freedesktop.Platform.VulkanLayer"

var branchRe = regexp.MustCompile(`^[0-9]{2}\.[0-9]{2}$`)

func gameToolsProgressFile(home string) string {
	return filepath.Join(home, "oros", "data", "gametools.json")
}

// gameApps are the catalog's game apps that are installed.
func gameApps(c catalog, installed map[string]string) []string {
	var ids []string
	for _, it := range c.Items {
		if it.Kind == "flatpak" && it.Section == "games" {
			if _, ok := installed[it.ID]; ok {
				ids = append(ids, it.ID)
			}
		}
	}
	sort.Strings(ids)
	return ids
}

// layerBranches reads which branches of the Vulkan layer extension point
// an app's metadata asks for ("version=24.08" or "versions=24.08;23.08"
// under [Extension org.freedesktop.Platform.VulkanLayer]).
func layerBranches(meta string) []string {
	var out []string
	in := false
	sc := bufio.NewScanner(strings.NewReader(meta))
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "[") {
			in = l == "[Extension "+gameLayerPoint+"]"
			continue
		}
		if !in {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || (k != "version" && k != "versions") {
			continue
		}
		for _, b := range strings.Split(v, ";") {
			if b = strings.TrimSpace(b); branchRe.MatchString(b) {
				out = append(out, b)
			}
		}
	}
	return out
}

var appMetadata = func(id string) (string, error) {
	out, err := exec.Command(flatpakBin, "--user", "info", "-m", id).Output()
	return string(out), err
}

var installedRuntimes = func() map[string]bool {
	out, err := exec.Command(flatpakBin, "--user", "list", "--runtime", "--columns=application,branch").Output()
	m := map[string]bool{}
	if err != nil {
		return m
	}
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 {
			m[f[0]+"//"+f[1]] = true
		}
	}
	return m
}

// gameLayerRefs are the layer refs the installed game apps need, and
// which of them are missing.
func gameLayerRefs(apps []string) (want, missing []string) {
	have := installedRuntimes()
	seen := map[string]bool{}
	for _, a := range apps {
		meta, err := appMetadata(a)
		if err != nil {
			continue
		}
		for _, b := range layerBranches(meta) {
			for _, l := range gameLayers {
				ref := l + "//" + b
				if seen[ref] {
					continue
				}
				seen[ref] = true
				want = append(want, ref)
				if !have[ref] {
					missing = append(missing, ref)
				}
			}
		}
	}
	sort.Strings(want)
	sort.Strings(missing)
	return want, missing
}

func overridesFile(home, app string) string {
	return filepath.Join(flatpakUserDir(home), "overrides", app)
}

// overlayOn: MANGOHUD=1 in the app's own override file.
func overlayOn(home, app string) bool {
	b, err := os.ReadFile(overridesFile(home, app))
	if err != nil {
		return false
	}
	in := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == "[Environment]"
			continue
		}
		if in && l == "MANGOHUD=1" {
			return true
		}
	}
	return false
}

func gameToolsStatus() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	c, err := loadCatalog()
	if err != nil {
		return fail(err, "")
	}
	apps := gameApps(c, flatpakInstalled())
	r := reply{"ok": true, "apps": len(apps)}
	if len(apps) == 0 {
		return r
	}
	want, missing := gameLayerRefs(apps)
	r["installed"] = len(want) > 0 && len(missing) == 0
	on := true
	for _, a := range apps {
		on = on && overlayOn(home, a)
	}
	r["overlay"] = on
	if p := readProgress(gameToolsProgressFile(home)); p["running"] == true {
		r["running"] = true
		r["progress"] = p["progress"]
	} else if p["progress"] != nil {
		r["last"] = p["progress"]
	}
	return r
}

// gameToolsStart installs the layers in the background.
func gameToolsStart() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	pf := gameToolsProgressFile(home)
	if p := readProgress(pf); p["running"] == true {
		if fi, err := os.Stat(pf); err == nil && time.Since(fi.ModTime()) < 20*time.Minute {
			return reply{"ok": false, "error": "busy"}
		}
	}
	writeProgressFile(pf, progress{Step: "start"})
	cmd := exec.Command(selfPath(), "gametools", "--install")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("gametools.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		writeProgressFile(pf, progress{Step: "start", Done: true, Error: err.Error()})
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true}
}

var flatpakOverride = func(args ...string) error {
	out, err := run(flatpakBin, append([]string{"--user", "override"}, args...)...)
	return cmdErrIf("flatpak override", out, err)
}

// gameOverlay turns the overlay on or off for every installed game app.
func gameOverlay(on bool) reply {
	c, err := loadCatalog()
	if err != nil {
		return fail(err, "")
	}
	apps := gameApps(c, flatpakInstalled())
	if len(apps) == 0 {
		return reply{"ok": false, "error": "no games"}
	}
	for _, a := range apps {
		arg := "--unset-env=MANGOHUD"
		if on {
			arg = "--env=MANGOHUD=1"
		}
		if err := flatpakOverride(arg, a); err != nil {
			return fail(err, "")
		}
	}
	return gameToolsStatus()
}

// gameToolsInstall: MangoHud must come; gamescope is not built for every
// branch, so a gamescope that cannot come is only logged.
func gameToolsInstall(report func(progress)) error {
	c, err := loadCatalog()
	if err != nil {
		return err
	}
	apps := gameApps(c, flatpakInstalled())
	if len(apps) == 0 {
		return errors.New("no games")
	}
	if err := flathubRemote(); err != nil {
		return err
	}
	_, missing := gameLayerRefs(apps)
	for i, ref := range missing {
		report(progress{Step: ref, Percent: 5 + 90*i/max(1, len(missing))})
		err := flatpakRun(func(string, int) {}, "install", "flathub", ref)
		if err != nil {
			if strings.Contains(ref, ".gamescope//") {
				fmt.Fprintf(os.Stderr, "gametools: %s: %v\n", ref, err)
				continue
			}
			return err
		}
	}
	return nil
}

func gameToolsMain(args []string) int {
	fs := flag.NewFlagSet("gametools", flag.ContinueOnError)
	install := fs.Bool("install", false, "install MangoHud and gamescope for the installed games")
	if err := fs.Parse(args); err != nil || !*install {
		fmt.Fprintln(os.Stderr, "usage: oros-system gametools --install")
		return 2
	}
	home, _ := os.UserHomeDir()
	pf := gameToolsProgressFile(home)
	report := func(p progress) { writeProgressFile(pf, p) }
	if err := gameToolsInstall(report); err != nil {
		report(progress{Step: "install", Done: true, Error: err.Error()})
		fmt.Fprintln(os.Stderr, "gametools:", err)
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true})
	return 0
}
