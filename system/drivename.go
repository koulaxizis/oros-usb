package main

// The device name orOS Drive uses on this stick or installed disk
// (DEV-ID, Drive study ΔΑ, Chris 2026-12-14). Every stick and every
// installed orOS has the host name "oros", so orOS Drive put them all in
// one Drive/oros folder in orOS, where the computers' folders mixed. Each
// one now gets its own name from its data partition: "orOS USB 3f2a" on
// a stick, "orOS Lenovo 3f2a" on a computer orOS is installed on (a new
// partition, so a new name, even when the home folder was copied from
// the stick). orOS Drive takes it from OROS_DRIVE_DEVICE (oros-drive
// DEV-ID) when it has no name saved yet; a name chosen in its settings
// wins, and a Drive already set up as "oros" is never renamed by itself:
// the System panel shows that it shares the name and offers the new one.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// driveDeviceEnv is the variable orOS Drive reads its default name from.
const driveDeviceEnv = "OROS_DRIVE_DEVICE"

// sharedDriveName is the name every stick had before DEV-ID.
const sharedDriveName = "oros"

var dmiDir = "/sys/class/dmi/id"

// dataPartitionUUID is the file system UUID of the partition that keeps
// the home folder ("" without one).
var dataPartitionUUID = func() string {
	t := persistenceTarget()
	if t == "" {
		return ""
	}
	out, err := run("findmnt", "-n", "-o", "UUID", "--target", t)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// driveDeviceName is this stick's or computer's name in orOS Drive, ""
// without a data partition (nothing of orOS Drive is kept then anyway).
func driveDeviceName() string {
	short := shortID(dataPartitionUUID())
	if short == "" {
		return ""
	}
	if installedSystem() {
		return "orOS " + computerVendor() + " " + short
	}
	return "orOS USB " + short
}

// shortID is the first four hex digits of a UUID, lower case.
func shortID(uuid string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(uuid) {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			b.WriteRune(r)
			if b.Len() == 4 {
				return b.String()
			}
		}
	}
	return ""
}

// computerVendor is the maker's name from the firmware ("Lenovo",
// "Dell"), "PC" when the firmware gives a placeholder.
func computerVendor() string {
	b, _ := os.ReadFile(filepath.Join(dmiDir, "sys_vendor"))
	v := strings.TrimSpace(string(b))
	low := strings.ToLower(v)
	for _, junk := range []string{"to be filled", "system manufacturer", "default string", "o.e.m", "oem", "not applicable", "unknown"} {
		if low == "" || strings.Contains(low, junk) {
			return "PC"
		}
	}
	for _, suffix := range []string{" inc.", " inc", " corporation", " corp.", " co., ltd.", " ltd.", " computer", " international"} {
		if strings.HasSuffix(strings.ToLower(v), suffix) {
			v = strings.TrimSpace(v[:len(v)-len(suffix)])
		}
	}
	if f := strings.Fields(v); len(f) > 0 {
		v = f[0]
	}
	v = strings.Trim(v, ",.")
	if len(v) > 1 && v == strings.ToUpper(v) && len(v) > 3 {
		v = v[:1] + strings.ToLower(v[1:]) // LENOVO -> Lenovo; HP, MSI, ASUS stay
	}
	if len(v) > 20 {
		v = v[:20]
	}
	if v == "" {
		return "PC"
	}
	return v
}

// driveSavedName is the name orOS Drive saved in app.json ("" before it
// was set up).
func driveSavedName(home string) string {
	b, err := os.ReadFile(driveSettings(home))
	if err != nil {
		return ""
	}
	var s struct {
		Device string `json:"device"`
	}
	_ = json.Unmarshal(b, &s)
	return s.Device
}

// driveEnv is the environment orOS Drive starts with.
func driveEnv() []string {
	env := os.Environ()
	if n := driveDeviceName(); n != "" {
		env = append(env, driveDeviceEnv+"="+n)
	}
	return env
}

// driveFreshCopy prepares a copied home folder's orOS Drive for a new
// computer (install.go): the installed disk is another device, so it
// gets its own name (name) and its mirrored folders move to that name's
// folder in orOS, and the stick's sync state goes, so the first sync
// there only adds (a fresh state never deletes, oros-drive mirror
// rules). The sign-in and the files waiting to go up stay.
func driveFreshCopy(home, name string) error {
	p := driveSettings(home)
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var s map[string]any
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	old, _ := s["device"].(string)
	if name == "" {
		delete(s, "device") // orOS Drive names it from OROS_DRIVE_DEVICE
	} else {
		s["device"] = name
	}
	if folders, ok := s["folders"].([]any); ok && old != "" && name != "" {
		from, to := "/internal/Drive/"+old+"/", "/internal/Drive/"+name+"/"
		for _, f := range folders {
			if m, ok := f.(map[string]any); ok {
				if r, ok := m["remote"].(string); ok && strings.HasPrefix(r, from) {
					m["remote"] = to + strings.TrimPrefix(r, from)
				}
			}
		}
	}
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	fi, _ := os.Stat(p)
	if err := os.WriteFile(p+".tmp", out, 0o600); err != nil {
		return err
	}
	if fi != nil {
		if st, ok := statOwner(fi); ok {
			_ = os.Chown(p+".tmp", st[0], st[1])
		}
	}
	if err := os.Rename(p+".tmp", p); err != nil {
		return err
	}
	return os.RemoveAll(filepath.Join(filepath.Dir(p), "state"))
}

// installedDriveName is the name an installed disk gets, from its new
// data partition mounted at dir.
func installedDriveName(dir string) string {
	out, err := run("findmnt", "-n", "-o", "UUID", "--target", dir)
	short := shortID(strings.TrimSpace(out))
	if err != nil || short == "" {
		return ""
	}
	return "orOS " + computerVendor() + " " + short
}

// statOwner is a file's owner and group.
func statOwner(fi os.FileInfo) ([2]int, bool) {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return [2]int{int(st.Uid), int(st.Gid)}, true
	}
	return [2]int{}, false
}

func driveNameMain(args []string) int {
	if n := driveDeviceName(); n != "" {
		os.Stdout.WriteString(n + "\n")
	}
	return 0
}
