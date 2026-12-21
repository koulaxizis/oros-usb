package main

import (
	"testing"
	"time"
)

// TestFnKeysShowTheirLevel: a key makes its change, writes the new level,
// and the page's waiting call gets it once; a page that only asks where
// things are gets no sign; nothing changes within the hold, no sign
// (OSD-1, beta.15 live test).
func TestFnKeysShowTheirLevel(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	oldRun, oldRead, oldHold, oldEvery := osdRun, osdRead, osdHold, osdEvery
	t.Cleanup(func() { osdRun, osdRead, osdHold, osdEvery = oldRun, oldRead, oldHold, oldEvery })
	var ran [][]string
	osdRun = func(a []string) error { ran = append(ran, a); return nil }
	osdRead = func(key string) (osdState, bool) { return osdState{Kind: "volume", Level: 55}, true }
	osdHold, osdEvery = 300*time.Millisecond, 5*time.Millisecond

	if osdMain([]string{"rm -rf"}) != 2 || len(ran) != 0 {
		t.Fatal("an unknown key ran something")
	}
	first := osdWait(0)
	if first["osd"] != nil {
		t.Fatalf("first call showed a sign: %v", first)
	}
	if r := osdWait(-1); r["osd"] != nil { // nothing pressed yet
		t.Fatalf("sign without a key: %v", r)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = osdKey("volume-up")
	}()
	r := osdWait(-1)
	s, ok := r["osd"].(osdState)
	if !ok || s.Kind != "volume" || s.Level != 55 || len(ran) != 1 || ran[0][0] != "wpctl" {
		t.Fatalf("got %v, ran %v", r, ran)
	}
	if again := osdWait(s.N); again["osd"] != nil {
		t.Fatalf("the same change shown twice: %v", again)
	}
}

// TestBrightnessDownKeepsItsFloorJoined: brightnessctl takes -n's value
// only when joined ("-n 2%" did nothing at all on the laptop).
func TestBrightnessDownKeepsItsFloorJoined(t *testing.T) {
	for _, a := range osdKeys["bright-down"] {
		if a == "-n" {
			t.Fatalf("bright-down passes -n with a separate value: %v", osdKeys["bright-down"])
		}
	}
}

// TestPowerButtonAsksFirst: the power button runs nothing and tells the
// page to ask (PWR-ASK, Chris 2026-12-21).
func TestPowerButtonAsksFirst(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	oldRun := osdRun
	t.Cleanup(func() { osdRun = oldRun })
	ran := 0
	osdRun = func([]string) error { ran++; return nil }
	if osdMain([]string{"power"}) != 0 || ran != 0 {
		t.Fatalf("power ran %d commands", ran)
	}
	if s, ok := readOSD(); !ok || s.Kind != "power" || s.N == 0 {
		t.Fatalf("state %+v %v", s, ok)
	}
}
