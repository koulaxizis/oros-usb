package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// The laptop's Fn keys with a sign on the screen (OSD-1, beta.15 live
// test 2026-12-20: the volume keys worked but showed nothing, so they
// looked dead). labwc runs "oros-system osd <key>" for each key; it makes
// the change and writes the new level into a small file in RAM. The System
// extension waits for that file with "osd.wait" (one call at a time, at
// most osdHold long) and shows the level for a moment over orOS.

type osdState struct {
	N     int64  `json:"n"`
	Kind  string `json:"kind"` // volume, mic, brightness, power
	Level int    `json:"level"`
	Muted bool   `json:"muted"`
}

func osdFile() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "oros-osd-"+strconv.Itoa(os.Getuid()))
}

// osdKeys are the keys and what each one runs (the same commands
// rc.xml ran before OSD-1). Brightness never goes below 2%: brightnessctl
// reads -n's value only when it is joined to it, so "-n 2%" turned
// "brightness down" into a plain info print (beta.15 live test).
var osdKeys = map[string][]string{
	"volume-up":   {"wpctl", "set-volume", "-l", "1.0", "@DEFAULT_AUDIO_SINK@", "5%+"},
	"volume-down": {"wpctl", "set-volume", "@DEFAULT_AUDIO_SINK@", "5%-"},
	"mute":        {"wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "toggle"},
	"mic-mute":    {"wpctl", "set-mute", "@DEFAULT_AUDIO_SOURCE@", "toggle"},
	"bright-up":   {"brightnessctl", "-q", "-c", "backlight", "set", "5%+"},
	"bright-down": {"brightnessctl", "-q", "--min-value=2%", "-c", "backlight", "set", "5%-"},
}

// osdRead says what a key's change left (variables for the tests).
var osdRead = func(key string) (osdState, bool) {
	switch key {
	case "bright-up", "bright-down":
		v, ok := brightness()
		return osdState{Kind: "brightness", Level: v}, ok
	case "mic-mute":
		out, err := run("wpctl", "get-volume", "@DEFAULT_AUDIO_SOURCE@")
		if err != nil {
			return osdState{}, false
		}
		v, muted, ok := parseVolume(out)
		return osdState{Kind: "mic", Level: v, Muted: muted}, ok
	}
	out, err := run("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@")
	if err != nil {
		return osdState{}, false
	}
	v, muted, ok := parseVolume(out)
	return osdState{Kind: "volume", Level: v, Muted: muted}, ok
}

var osdRun = func(args []string) error {
	_, err := run(args[0], args[1:]...)
	return err
}

func osdMain(args []string) int {
	if len(args) != 1 || (osdKeys[args[0]] == nil && args[0] != "power") {
		fmt.Fprintln(os.Stderr, "usage: oros-system osd volume-up|volume-down|mute|mic-mute|bright-up|bright-down|power")
		return 2
	}
	if err := osdKey(args[0]); err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return 1
	}
	return 0
}

func osdKey(key string) error {
	var s osdState
	ok := true
	if key == "power" {
		// The power button (PWR-ASK): nothing changes here; orOS asks
		// whether to shut down (logind leaves a short press to labwc).
		s.Kind = "power"
	} else {
		if err := osdRun(osdKeys[key]); err != nil {
			return err
		}
		s, ok = osdRead(key)
	}
	if !ok {
		return nil
	}
	// Milliseconds: the page reads n as a JavaScript number, exact only up
	// to 2^53. A UnixNano n came back rounded, never equal to the file's,
	// so every osd.wait answered at once and the extension started
	// oros-system some 47 times a second (OSD-LOOP, laptop 2026-12-22).
	s.N = time.Now().UnixMilli()
	b, _ := json.Marshal(s)
	tmp := osdFile() + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, osdFile())
}

func readOSD() (osdState, bool) {
	var s osdState
	b, err := os.ReadFile(osdFile())
	if err != nil || json.Unmarshal(b, &s) != nil {
		return osdState{}, false
	}
	if s.N > osdNanoFloor { // a file written in nanoseconds before OSD-LOOP
		s.N /= int64(time.Millisecond)
	}
	return s, true
}

// osdNanoFloor: an n above it is in nanoseconds (milliseconds stay under
// it for thousands of years).
const osdNanoFloor = 1 << 47

var (
	osdHold  = 20 * time.Second
	osdEvery = 100 * time.Millisecond
)

// osdWait answers "osd.wait": since is the last n the page showed. A
// first call (since 0) only learns where things are; later calls wait
// until a key changes something or osdHold passes.
func osdWait(since int64) reply {
	s, ok := readOSD()
	if since == 0 {
		return reply{"ok": true, "n": s.N}
	}
	end := time.Now().Add(osdHold)
	for !(ok && s.N != since) {
		if time.Now().After(end) {
			return reply{"ok": true, "n": since}
		}
		time.Sleep(osdEvery)
		s, ok = readOSD()
	}
	return reply{"ok": true, "n": s.N, "osd": s}
}
