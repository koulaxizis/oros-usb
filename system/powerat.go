package main

// Shut down later (orOS PWR-AT, Soffitta tool 1 = orOS proposal P1,
// Chris 2026-12-19 «Ναι, όπως προτείνεται»): orOS's Quick settings ›
// Power › Later… asks the System extension for "power.at" with an
// action and a delay. Chromium starts this host for each message and it
// ends after the answer, so the timer is a small file
// (~/oros/data/power-at.json) and a waiter ("oros-system power-wait",
// detached with Setsid, in the person's session so polkit still lets it
// power off) runs the action when the time comes. orOS Portable's
// launcher does the same (oros-portable launcher/powerat.go).
//
// Shared rules with Soffitta (Gate Claude/Κοινό/shared/soffitta-oros/
// native-shutdown.md): only an action from a fixed set and 60..86400
// seconds come from the page; programs run without a shell and never
// force apps closed. Cancel removes the file; the waiter checks it every
// few seconds and ends when it is gone or holds another timer. A timer
// from another boot, or one the computer slept through (more than two
// minutes late), is dropped and never run.

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	powerAtMin  = 60
	powerAtMax  = 86400
	powerAtLate = 2 * time.Minute
	powerAtPoll = 5 * time.Second
)

type powerAt struct {
	Action string `json:"action"`
	At     int64  `json:"at"` // Unix ms
	Token  string `json:"token"`
	Boot   string `json:"boot"`
}

// Tests replace these.
var (
	powerAtNow  = time.Now
	powerAtFile = func() string {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "oros", "data", "power-at.json")
	}
	powerAtStart = func(token string) error {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := exec.Command(exe, "power-wait", token)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return err
		}
		return cmd.Process.Release()
	}
	powerAtRun = func(action string) error {
		var out string
		var err error
		switch action {
		case "off":
			out, err = run("systemctl", "poweroff")
		case "reboot":
			out, err = run("systemctl", "reboot")
		case "sleep":
			if r := suspend(); r["ok"] != true {
				return errors.New("suspend failed")
			}
			return nil
		case "hibernate":
			out, err = run("systemctl", "hibernate")
		default:
			return errors.New("unknown action")
		}
		if err != nil {
			logf("power-wait %s: %v %s", action, err, strings.TrimSpace(out))
		}
		return err
	}
	powerAtBoot = func() string {
		b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
		return strings.TrimSpace(string(b))
	}
	// Hibernate only where logind lets this session do it without a
	// password ("yes"); a live stick usually has no swap for it.
	powerAtHibernate = func() bool {
		out, err := run("busctl", "call", "org.freedesktop.login1", "/org/freedesktop/login1",
			"org.freedesktop.login1.Manager", "CanHibernate")
		return err == nil && strings.TrimSpace(out) == `s "yes"`
	}
)

func powerAtActions() []string {
	a := []string{"off", "reboot", "sleep"}
	if powerAtHibernate() {
		a = append(a, "hibernate")
	}
	return a
}

func readPowerAt() (powerAt, bool) {
	b, err := os.ReadFile(powerAtFile())
	if err != nil {
		return powerAt{}, false
	}
	var p powerAt
	if json.Unmarshal(b, &p) != nil || p.Token == "" || p.At <= 0 {
		return powerAt{}, false
	}
	return p, true
}

func writePowerAt(p powerAt) error {
	b, _ := json.Marshal(p)
	f := powerAtFile()
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(f+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(f+".new", f)
}

func powerAtReply(p powerAt, on bool) reply {
	if !on {
		return reply{"ok": true, "action": "", "actions": powerAtActions()}
	}
	return reply{"ok": true, "action": p.Action, "at": p.At, "actions": powerAtActions()}
}

// powerAtSchedule starts a timer ("power.at"), replacing one that runs.
func powerAtSchedule(action string, secs int) reply {
	ok := false
	for _, a := range powerAtActions() {
		ok = ok || a == action
	}
	if !ok {
		return reply{"ok": false, "error": "unknown action"}
	}
	if secs < powerAtMin || secs > powerAtMax {
		return reply{"ok": false, "error": "delay out of range"}
	}
	var r [12]byte
	if _, err := rand.Read(r[:]); err != nil {
		return reply{"ok": false, "error": err.Error()}
	}
	p := powerAt{Action: action, At: powerAtNow().Add(time.Duration(secs) * time.Second).UnixMilli(),
		Token: hex.EncodeToString(r[:]), Boot: powerAtBoot()}
	if err := writePowerAt(p); err != nil {
		return reply{"ok": false, "error": err.Error()}
	}
	if err := powerAtStart(p.Token); err != nil {
		os.Remove(powerAtFile())
		return reply{"ok": false, "error": err.Error()}
	}
	return powerAtReply(p, true)
}

// powerAtStatus ("power.timer"): the timer that runs; a stale one goes.
func powerAtStatus() reply {
	p, ok := readPowerAt()
	if !ok {
		return powerAtReply(powerAt{}, false)
	}
	if p.Boot != powerAtBoot() || powerAtNow().Sub(time.UnixMilli(p.At)) > powerAtLate {
		os.Remove(powerAtFile())
		return powerAtReply(powerAt{}, false)
	}
	return powerAtReply(p, true)
}

func powerAtCancel() reply {
	if err := os.Remove(powerAtFile()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return reply{"ok": false, "error": err.Error()}
	}
	return powerAtReply(powerAt{}, false)
}

// powerWaitMain is "oros-system power-wait <token>".
func powerWaitMain(args []string, sleep func(time.Duration)) int {
	if len(args) != 1 || args[0] == "" {
		return 2
	}
	for {
		p, ok := readPowerAt()
		if !ok || p.Token != args[0] || p.Boot != powerAtBoot() {
			return 0
		}
		left := time.UnixMilli(p.At).Sub(powerAtNow())
		if left <= 0 {
			os.Remove(powerAtFile())
			if -left > powerAtLate {
				return 0
			}
			if powerAtRun(p.Action) != nil {
				return 1
			}
			return 0
		}
		sleep(min(left, powerAtPoll))
	}
}
