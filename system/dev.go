package main

// Developer mode (gap list item 9, K9, Chris 2026-12-14): a terminal and
// Linux boxes for the owner who writes code. Off by default; System ›
// Developer mode turns it on for this user (~/oros/data/developer.json).
//
// The terminal is foot (app id "oros-terminal", labwc's title bar) with
// bash in the home folder. The system itself stays read-only as before:
// sudo still allows only the listed oros-system commands, and every
// start of the computer brings the image's system back. Programs go into
// Linux boxes instead: distrobox on rootless podman, each box a whole
// Debian, Ubuntu, Fedora or Arch where the person is root and installs
// what they like (apt, dnf, pacman), sharing the home folder. Boxes and
// their images live in the home folder (~/.local/share/containers), so
// they stay on a stick with a persistence partition and on an installed
// orOS. Turning developer mode off keeps the boxes; removing one is a
// separate, asked-for step.

import (
	"encoding/json"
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

const devTerminalID = "oros-terminal"

// devImages are the boxes the panel offers, by the name it shows. Only
// these images are ever pulled (full names, no registry search).
var devImages = map[string]string{
	"debian": "docker.io/library/debian:stable",
	"ubuntu": "docker.io/library/ubuntu:latest",
	"fedora": "registry.fedoraproject.org/fedora:latest",
	"arch":   "docker.io/library/archlinux:latest",
}

// A box name: what distrobox and podman both accept, short enough for a
// host name.
var devNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`)

type devSettings struct {
	On bool `json:"on"`
}

func devFile(home string) string { return filepath.Join(home, "oros", "data", "developer.json") }
func devProgressFile(home string) string {
	return filepath.Join(home, "oros", "data", "developer-box.json")
}

func readDev(home string) devSettings {
	var s devSettings
	if b, err := os.ReadFile(devFile(home)); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func writeDev(home string, s devSettings) error {
	f := devFile(home)
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(s)
	if err := os.WriteFile(f+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f+".tmp", f)
}

type devBox struct {
	Name  string `json:"name"`
	Image string `json:"image"`
	State string `json:"state"`
}

// devListBoxes reads podman's list of distrobox's containers.
var devListBoxes = func() ([]devBox, error) {
	out, err := exec.Command("podman", "ps", "-a", "--filter", "label=manager=distrobox", "--format", "json").Output()
	if err != nil {
		return nil, err
	}
	return parseDevBoxes(out)
}

func parseDevBoxes(out []byte) ([]devBox, error) {
	var rows []struct {
		Names []string
		Image string
		State string
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, err
	}
	boxes := []devBox{}
	for _, r := range rows {
		if len(r.Names) == 0 || !devNameRe.MatchString(r.Names[0]) {
			continue
		}
		boxes = append(boxes, devBox{Name: r.Names[0], Image: r.Image, State: r.State})
	}
	sort.Slice(boxes, func(i, j int) bool { return boxes[i].Name < boxes[j].Name })
	return boxes, nil
}

func devHas(name string) bool { _, err := exec.LookPath(name); return err == nil }

func devStatus() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	s := readDev(home)
	r := reply{"ok": true, "on": s.On, "terminal": devHas("foot"), "boxesOK": devHas("distrobox") && devHas("podman")}
	kinds := make([]string, 0, len(devImages))
	for k := range devImages {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	r["kinds"] = kinds
	if s.On && r["boxesOK"] == true {
		if b, err := devListBoxes(); err == nil {
			r["boxes"] = b
		} else {
			r["boxes"] = []devBox{}
		}
	}
	if p := readProgress(devProgressFile(home)); p["running"] == true {
		r["making"] = p["progress"]
	}
	return r
}

func devSet(on bool) reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	if err := writeDev(home, devSettings{On: on}); err != nil {
		return fail(err, "")
	}
	return devStatus()
}

// devTerminalArgs is foot's command line: bash in the home folder, or a
// box's shell.
func devTerminalArgs(home, box string) []string {
	a := []string{"--app-id=" + devTerminalID, "--working-directory=" + home}
	if box != "" {
		a = append(a, "--title="+box, "--", "distrobox", "enter", box)
	}
	return a
}

var devStart = func(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("developer.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// devOn is the gate of every developer command: the mode must be on.
func devOn() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if !readDev(home).On {
		return "", errors.New("developer mode is off")
	}
	return home, nil
}

func devTerminal(box string) reply {
	home, err := devOn()
	if err != nil {
		return fail(err, "")
	}
	if box != "" && !devNameRe.MatchString(box) {
		return reply{"ok": false, "error": "bad name"}
	}
	if err := devStart("foot", devTerminalArgs(home, box)...); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true}
}

// devCreate makes a box in the background (pulling the image can take
// minutes); devStatus shows "making" until it is done.
func devCreate(name, kind string) reply {
	home, err := devOn()
	if err != nil {
		return fail(err, "")
	}
	if !devNameRe.MatchString(name) {
		return reply{"ok": false, "error": "bad name"}
	}
	if _, ok := devImages[kind]; !ok {
		return reply{"ok": false, "error": "unknown kind"}
	}
	if boxes, err := devListBoxes(); err == nil {
		for _, b := range boxes {
			if b.Name == name {
				return reply{"ok": false, "error": "exists"}
			}
		}
	}
	pf := devProgressFile(home)
	if p := readProgress(pf); p["running"] == true {
		if fi, err := os.Stat(pf); err == nil && time.Since(fi.ModTime()) < 30*time.Minute {
			return reply{"ok": false, "error": "busy"}
		}
	}
	writeProgressFile(pf, progress{Step: name})
	if err := devStart(selfPath(), "dev", "--create", name, "--kind", kind); err != nil {
		writeProgressFile(pf, progress{Step: name, Done: true, Error: err.Error()})
		return fail(err, "")
	}
	return reply{"ok": true}
}

// devRemoveBox deletes a box and what was installed in it; the home
// folder it shared stays.
func devRemoveBox(name string) reply {
	if _, err := devOn(); err != nil {
		return fail(err, "")
	}
	if !devNameRe.MatchString(name) {
		return reply{"ok": false, "error": "bad name"}
	}
	if out, err := exec.Command("distrobox", "rm", "--force", name).CombinedOutput(); err != nil {
		return fail(err, string(out))
	}
	return devStatus()
}

// devCreateArgs is distrobox's command line for a new box.
func devCreateArgs(name, kind string) []string {
	return []string{"create", "--yes", "--name", name, "--image", devImages[kind]}
}

// devMain: "oros-system dev --create NAME --kind KIND" (started by
// devCreate, as the user).
func devMain(args []string) int {
	fs := flag.NewFlagSet("dev", flag.ContinueOnError)
	create := fs.String("create", "", "make a box with this name")
	kind := fs.String("kind", "debian", "debian, ubuntu, fedora or arch")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *create == "" || !devNameRe.MatchString(*create) {
		fmt.Fprintln(os.Stderr, "dev: --create NAME (a-z, 0-9, -)")
		return 2
	}
	if _, ok := devImages[*kind]; !ok {
		fmt.Fprintln(os.Stderr, "dev: unknown --kind")
		return 2
	}
	home, _ := os.UserHomeDir()
	pf := devProgressFile(home)
	cmd := exec.Command("distrobox", devCreateArgs(*create, *kind)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		writeProgressFile(pf, progress{Step: *create, Done: true, Error: err.Error()})
		return 1
	}
	writeProgressFile(pf, progress{Step: *create, Percent: 100, Done: true})
	return 0
}

// selftestDev (boot tests, inside the session as the user): the terminal
// is there, distrobox runs, and podman runs rootless with this user's
// subordinate ids (pulling a box needs the internet, which tests lack).
func selftestDev(check func(string, error), info func(string, string)) {
	out, err := run("foot", "--version")
	check("foot "+lastLine(out), err)
	out, err = run("distrobox", "--version")
	check("distrobox "+lastLine(out), err)
	out, err = run("podman", "info", "--format", "{{.Host.Security.Rootless}} {{.Store.GraphDriverName}} {{.Host.IDMappings.UIDMap}}")
	if err == nil && !strings.HasPrefix(strings.TrimSpace(out), "true") {
		err = fmt.Errorf("not rootless: %s", out)
	}
	check("podman rootless "+lastLine(out), err)
}
