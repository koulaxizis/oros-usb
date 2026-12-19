package main

// Keep awake while a long job runs (orOS P5, Soffitta tool 6, Chris
// 2026-12-19 «Ναι, με μακριές εργασίες»): a Studio render, a Photo Lab
// batch or a long sync sets <html data-oros-awake-job="1"> and the ping
// says job. Unlike Keep awake, the screen may still go dark: swayidle
// keeps running and only its "systemctl suspend" is refused, because
// the idle supervisor (idleMain) holds a logind "sleep" block
// inhibitor while job pings come (Gate Κοινό/shared/soffitta-oros/
// native-keepawake.md: tied to a living handle, so a crash lets go;
// the power plan and settings are never changed; a closed lid still
// sleeps).

import (
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

// jobFile: like awakeFile, touched by every ping with job and removed by
// the first ping without it; in RAM, so a new boot never starts held.
func jobFile() string { return runtimeFile("oros-awake-job-" + strconv.Itoa(os.Getuid())) }

func jobMark(on bool) {
	if !on {
		_ = os.Remove(jobFile())
		return
	}
	_ = os.WriteFile(jobFile(), []byte("1\n"), 0o600)
	now := time.Now()
	_ = os.Chtimes(jobFile(), now, now)
}

func jobHeld(now time.Time) bool {
	st, err := os.Stat(jobFile())
	return err == nil && now.Sub(st.ModTime()) < awakeFresh
}

// jobInhibit takes logind's sleep block; the returned function lets go.
// Tests replace it.
var jobInhibit = func() (func(), error) {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, err
	}
	var fd dbus.UnixFD
	err = conn.Object("org.freedesktop.login1", "/org/freedesktop/login1").
		Call("org.freedesktop.login1.Manager.Inhibit", 0, "sleep", "orOS", "orOS Keep awake", "block").Store(&fd)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return func() { _ = syscall.Close(int(fd)); conn.Close() }, nil
}

// jobStep takes or lets go of the block for one look; release is what
// the last step holds (nil = nothing).
func jobStep(held bool, release func()) func() {
	if held && release == nil {
		r, err := jobInhibit()
		if err != nil {
			logf("idle: no sleep block for a long job: %v", err)
			return nil
		}
		logf("idle: a long job keeps the computer awake")
		return r
	}
	if !held && release != nil {
		release()
		return nil
	}
	return release
}

// holdJobs looks every 5 s until stop closes, then lets go.
func holdJobs(stop <-chan struct{}) {
	var release func()
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		release = jobStep(jobHeld(time.Now()), release)
		select {
		case <-stop:
			if release != nil {
				release()
			}
			return
		case <-tick.C:
		}
	}
}
