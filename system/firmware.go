package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"sync"
)

// Firmware updates (K4, gap list 11): fwupd brings the vendors' signed
// firmware from the LVFS for docks, SSDs, mice, keyboards, Thunderbolt
// controllers, fingerprint readers and many laptops' UEFI. The System
// panel checks when the person asks and updates one device at a time after
// a yes, owner only. fwupd lets the session install signed ("trusted")
// firmware without a password; nothing else is allowed (50-oros.rules),
// no reports are uploaded (the hook empties the LVFS ReportURI), and on a
// stick UEFI firmware waits until orOS is installed: its capsule would go
// to the stick's boot partition and needs the next start from there.

type fwRelease struct {
	Version string `json:"version"`
	Summary string `json:"summary"`
	Urgency string `json:"urgency,omitempty"`
}

type fwDevice struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Vendor  string    `json:"vendor,omitempty"`
	Version string    `json:"version"`
	Release fwRelease `json:"release"`
	Reboot  bool      `json:"reboot,omitempty"` // takes effect at the next start
	// Wait says why it cannot be updated here ("install": on a stick).
	Wait string `json:"wait,omitempty"`
}

// fwupdRun runs fwupdmgr; a variable for tests.
var fwupdRun = func(args ...string) (string, error) { return run("fwupdmgr", args...) }

var fwDeviceID = regexp.MustCompile(`^[0-9a-f]{40}$`)

// parseFwUpdates reads "fwupdmgr get-updates --json".
func parseFwUpdates(out string, installed bool) ([]fwDevice, error) {
	var l struct {
		Devices []struct {
			Name, DeviceId, Version, Plugin, Vendor string
			Flags                                   []string
			Releases                                []struct {
				Version, Summary, Urgency string
				Flags                     []string
			}
		}
	}
	// Warnings on stderr come in the same output: read the JSON object.
	if i, j := strings.IndexByte(out, '{'), strings.LastIndexByte(out, '}'); i >= 0 && j > i {
		out = out[i : j+1]
	}
	if err := json.Unmarshal([]byte(out), &l); err != nil {
		return nil, err
	}
	res := []fwDevice{}
	for _, d := range l.Devices {
		if len(d.Releases) == 0 || !fwDeviceID.MatchString(d.DeviceId) {
			continue
		}
		r := d.Releases[0]
		dev := fwDevice{ID: d.DeviceId, Name: d.Name, Vendor: d.Vendor, Version: d.Version,
			Release: fwRelease{Version: r.Version, Summary: r.Summary, Urgency: r.Urgency}}
		for _, f := range d.Flags {
			if f == "needs-reboot" || f == "needs-shutdown" {
				dev.Reboot = true
			}
		}
		if !installed && strings.HasPrefix(d.Plugin, "uefi") {
			dev.Wait = "install"
		}
		res = append(res, dev)
	}
	return res, nil
}

var fw struct {
	sync.Mutex
	busy    string // the device being updated
	err     string // the last update's error
	done    string // the last device updated
	devices []fwDevice
	checked bool
}

// firmwareCheck refreshes the LVFS list and says which devices have new
// firmware.
func firmwareCheck() reply {
	out, err := fwupdRun("refresh")
	if err != nil && !strings.Contains(strings.ToLower(out), "up to date") && !strings.Contains(strings.ToLower(out), "up-to-date") {
		return fail(err, out)
	}
	out, err = fwupdRun("get-updates", "--json", "--no-unreported-check")
	devs, perr := parseFwUpdates(out, installedSystem())
	if perr != nil {
		low := strings.ToLower(out)
		if strings.Contains(low, "no updat") || strings.Contains(low, "no updatable") || strings.Contains(low, "no devices") {
			devs = []fwDevice{}
		} else if err != nil {
			return fail(err, out)
		} else {
			return fail(perr, "")
		}
	}
	fw.Lock()
	fw.devices, fw.checked = devs, true
	fw.Unlock()
	return firmwareStatus()
}

func firmwareStatus() reply {
	fw.Lock()
	defer fw.Unlock()
	devs := fw.devices
	if devs == nil {
		devs = []fwDevice{}
	}
	return reply{"ok": true, "checked": fw.checked, "devices": devs, "busy": fw.busy, "error": fw.err, "done": fw.done}
}

// firmwareUpdate starts one device's update (owner only, after a yes in
// the panel) and returns; firmware.status follows it.
func firmwareUpdate(id string) reply {
	fw.Lock()
	defer fw.Unlock()
	if fw.busy != "" {
		return reply{"ok": false, "error": "an update is running"}
	}
	var dev *fwDevice
	for i := range fw.devices {
		if fw.devices[i].ID == id {
			dev = &fw.devices[i]
		}
	}
	if dev == nil || !fwDeviceID.MatchString(id) {
		return reply{"ok": false, "error": "check for firmware first"}
	}
	if dev.Wait != "" {
		return reply{"ok": false, "error": "install orOS first"}
	}
	fw.busy, fw.err, fw.done = id, "", ""
	go func() {
		out, err := fwupdRun("update", id, "--no-reboot-check", "--no-unreported-check", "--no-history")
		if err != nil && strings.Contains(out, "--no-history") {
			// An older fwupdmgr without that option.
			out, err = fwupdRun("update", id, "--no-reboot-check", "--no-unreported-check")
		}
		fw.Lock()
		defer fw.Unlock()
		fw.busy = ""
		if err != nil {
			fw.err = fail(err, out)["error"].(string)
			return
		}
		fw.done = id
		kept := fw.devices[:0]
		for _, d := range fw.devices {
			if d.ID != id {
				kept = append(kept, d)
			}
		}
		fw.devices = kept
	}()
	return reply{"ok": true}
}
