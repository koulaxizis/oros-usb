package main

// orOS Drive on the stick (wave R2, Chris 2026-12-11: REAPER's projects
// sync through orOS Drive in Μουσική/Projects). The image carries the
// newest orOS Drive release (scripts/build.sh, checked against its
// SHA256SUMS.txt) at /opt/oros/drive/linux/orosdrive, where orOS Portable
// also finds it. Its settings, sign-in and cache live in the home folder
// (persistence), as on any Linux computer; the vault key goes into the
// session's keyring (Secret Service).
//
//   - "drive.open" (System panel): starts orOS Drive with its settings
//     page (Dropbox sign-in, the passphrase, folders, and "The orOS disk
//     as a folder", which shows the whole orOS disk at ~/orOS through
//     FUSE, so REAPER opens and saves projects there), or opens the page
//     when it already runs.
//   - oros-kiosk starts it in the background at every start once it has
//     settings (app.json).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var driveBin = "/opt/oros/drive/linux/orosdrive"

func driveSettings(home string) string {
	return filepath.Join(home, ".config", "orOS Drive", "app.json")
}

// driveRunning: orOS Drive's app is running for this user.
func driveRunning() bool {
	out, err := run("pgrep", "-u", strconv.Itoa(os.Getuid()), "-x", "orosdrive")
	return err == nil && strings.TrimSpace(out) != ""
}

func driveStatus() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	_, e := os.Stat(driveBin)
	_, s := os.Stat(driveSettings(home))
	r := reply{"ok": true, "installed": e == nil, "setUp": s == nil, "running": driveRunning(),
		"persistent": persistenceTarget() != ""}
	if fi, err := os.Stat(filepath.Join(home, "orOS")); err == nil && fi.IsDir() {
		r["disk"] = filepath.Join(home, "orOS")
	}
	// DEV-ID: a Drive set up before each stick had its own name is still
	// called "oros" like every other stick; it is never renamed by itself.
	if name := driveDeviceName(); name != "" {
		r["name"] = name
		if saved := driveSavedName(home); saved != "" {
			r["saved"] = saved
			r["sharedName"] = strings.EqualFold(saved, sharedDriveName)
		}
	}
	if e == nil {
		out, _ := run(driveBin, "version")
		r["version"] = strings.TrimPrefix(strings.TrimSpace(out), "orosdrive ")
	}
	return r
}

func driveOpen() reply {
	if _, err := os.Stat(driveBin); err != nil {
		return reply{"ok": false, "error": "orOS Drive is not on this stick"}
	}
	args := []string{"run", "--no-tray"}
	if driveRunning() {
		args = []string{"open"}
	}
	cmd := exec.Command(driveBin, args...)
	cmd.Env = driveEnv() // its own name in orOS (DEV-ID, drivename.go)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("drive.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true, "started": true}
}

// selftestDrive checks that orOS Drive runs and that FUSE is there for
// the orOS disk as a folder (boot tests).
func selftestDrive(check func(string, error), info func(string, string)) {
	out, err := run(driveBin, "version")
	check("orOS Drive "+strings.TrimSpace(out), err)
	if n := driveDeviceName(); n != "" {
		info("orOS Drive device name", n)
	}
	_, err = os.Stat("/dev/fuse")
	check("FUSE device", err)
	_, err = exec.LookPath("fusermount3")
	check("fusermount3", err)
}

// driveRename gives a Drive set up as "oros" (before DEV-ID) this
// stick's own name, on the person's yes in the System panel: orOS Drive
// stops, its mirrored folders move to the new name's folder in orOS and
// its sync state goes, so the next sync only adds (nothing is deleted
// in orOS or here; the old Drive/oros folder stays for the person to
// tidy), and it starts again.
func driveRename() reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	name := driveDeviceName()
	if name == "" {
		return reply{"ok": false, "error": "no persistence partition"}
	}
	if !strings.EqualFold(driveSavedName(home), sharedDriveName) {
		return reply{"ok": false, "error": "orOS Drive already has its own name"}
	}
	wasRunning := driveRunning()
	if wasRunning {
		_, _ = run("pkill", "-TERM", "-u", strconv.Itoa(os.Getuid()), "-x", "orosdrive")
		for i := 0; i < 50 && driveRunning(); i++ {
			time.Sleep(200 * time.Millisecond)
		}
		if driveRunning() {
			return reply{"ok": false, "error": "orOS Drive did not stop; try again"}
		}
	}
	if err := driveFreshCopy(home, name); err != nil {
		return fail(err, "")
	}
	if wasRunning {
		cmd := exec.Command(driveBin, "run", "--no-tray", "--background")
		cmd.Env = driveEnv()
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if f := logFile("drive.log"); f != nil {
			cmd.Stdout, cmd.Stderr = f, f
			defer f.Close()
		}
		if err := cmd.Start(); err == nil {
			go func() { _ = cmd.Wait() }()
		}
	}
	return reply{"ok": true, "name": name}
}
