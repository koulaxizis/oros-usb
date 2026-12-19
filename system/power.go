package main

// Power profiles (orOS USB gap list item 7, Chris 2026-12-14): Energy
// saver, Balanced and Performance through power-profiles-daemon, which
// sets what the hardware offers (the processor's energy preference, the
// laptop's platform profile). System › Energy shows the three where the
// daemon runs; orOS's own Energy saver (Quick settings, also turned on by
// a low battery: <html data-oros-saver>) switches to Energy saver and
// back to the profile the person chose, kept in ~/oros/data/power.json.
// The polkit rule (50-oros.rules) lets the session switch without a
// password, as for Wi-Fi and restart.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

var powerProfileNames = []string{"power-saver", "balanced", "performance"}

var powerCtl = func(args ...string) (string, error) { return run("powerprofilesctl", args...) }

type powerSettings struct {
	Profile string `json:"profile,omitempty"` // the person's own choice; saver mode returns here
}

func powerFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "oros", "data", "power.json")
}

func readPowerSettings() powerSettings {
	var s powerSettings
	if b, err := os.ReadFile(powerFile()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	if !validProfile(s.Profile) {
		s.Profile = ""
	}
	return s
}

func writePowerSettings(s powerSettings) error {
	f := powerFile()
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(s)
	if err := os.WriteFile(f+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f+".tmp", f)
}

func validProfile(p string) bool {
	for _, n := range powerProfileNames {
		if p == n {
			return true
		}
	}
	return false
}

// parseProfiles reads `powerprofilesctl list`: a profile line is its name
// and a colon, "* " in front of the active one; the indented lines under
// it (CpuDriver:, Degraded:) are details.
func parseProfiles(out string) (choices []string, active string) {
	for _, l := range strings.Split(out, "\n") {
		cur := strings.HasPrefix(l, "* ")
		name := strings.TrimSpace(strings.TrimPrefix(l, "* "))
		if !strings.HasSuffix(name, ":") || (!cur && strings.HasPrefix(l, "    ")) {
			continue
		}
		name = strings.TrimSuffix(name, ":")
		if !validProfile(name) {
			continue
		}
		choices = append(choices, name)
		if cur {
			active = name
		}
	}
	// The daemon lists performance first; the panel shows them in order.
	var ordered []string
	for _, n := range powerProfileNames {
		for _, c := range choices {
			if c == n {
				ordered = append(ordered, n)
			}
		}
	}
	return ordered, active
}

func powerProfiles() reply {
	out, err := powerCtl("list")
	if err != nil {
		return reply{"ok": true, "available": false}
	}
	choices, active := parseProfiles(out)
	if len(choices) < 2 {
		return reply{"ok": true, "available": false}
	}
	return reply{"ok": true, "available": true, "choices": choices, "current": active, "chosen": readPowerSettings().Profile}
}

// powerProfileSet is the person's choice in System › Energy: it is kept,
// so orOS's Energy saver comes back to it.
func powerProfileSet(p string) reply {
	if !validProfile(p) {
		return reply{"ok": false, "error": "unknown profile"}
	}
	if out, err := powerCtl("set", p); err != nil {
		return fail(cmdErr("powerprofilesctl", out, err), "")
	}
	s := readPowerSettings()
	s.Profile = p
	_ = writePowerSettings(s)
	return reply{"ok": true, "current": p}
}

// powerSaver follows orOS's Energy saver: on switches to the daemon's
// power-saver; off returns to the person's choice (balanced until one),
// only when the saver is what is active, so a choice made meanwhile stays.
func powerSaver(on bool) reply {
	out, err := powerCtl("get")
	if err != nil {
		return reply{"ok": true, "available": false}
	}
	cur := strings.TrimSpace(out)
	want := ""
	switch {
	case on && cur != "power-saver":
		want = "power-saver"
	case !on && cur == "power-saver":
		// A person who chose Energy saver here keeps it.
		switch want = readPowerSettings().Profile; want {
		case "":
			want = "balanced"
		case "power-saver":
			want = ""
		}
	}
	if want == "" {
		return reply{"ok": true, "current": cur}
	}
	if out, err := powerCtl("set", want); err != nil {
		return fail(cmdErr("powerprofilesctl", out, err), "")
	}
	return reply{"ok": true, "current": want}
}

// powerRestore puts the person's choice back when the session starts:
// power-profiles-daemon keeps its state under /var, which a live system
// forgets, so every start was Balanced again (beta.14 live test). orOS's
// Energy saver, when on, switches to power-saver right after (the System
// extension calls power.saver when the page loads).
func powerRestore() {
	want := readPowerSettings().Profile
	if want == "" {
		return
	}
	out, err := powerCtl("get")
	if err != nil || strings.TrimSpace(out) == want {
		return
	}
	if out, err := powerCtl("set", want); err != nil {
		logf("power: %v", cmdErr("powerprofilesctl", out, err))
	}
}
