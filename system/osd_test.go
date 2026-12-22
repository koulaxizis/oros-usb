package main

import (
	"os"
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

// TestFnKeyNumberSurvivesThePage: the page reads n as a JavaScript number
// (a float64) and sends it back; it must come back equal, or every
// osd.wait answers at once and the extension calls oros-system without
// pause (OSD-LOOP, about 47 starts a second on the laptop, 2026-12-22).
func TestFnKeyNumberSurvivesThePage(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	oldRun, oldRead, oldHold, oldEvery := osdRun, osdRead, osdHold, osdEvery
	t.Cleanup(func() { osdRun, osdRead, osdHold, osdEvery = oldRun, oldRead, oldHold, oldEvery })
	osdRun = func([]string) error { return nil }
	osdRead = func(string) (osdState, bool) { return osdState{Kind: "volume", Level: 40}, true }
	osdHold, osdEvery = 100*time.Millisecond, 5*time.Millisecond
	if err := osdKey("volume-up"); err != nil {
		t.Fatal(err)
	}
	s, _ := readOSD()
	back := int64(float64(s.N)) // what the page sends back
	if back != s.N {
		t.Fatalf("n %d comes back from the page as %d", s.N, back)
	}
	start := time.Now()
	if r := osdWait(back); r["osd"] != nil || time.Since(start) < osdHold {
		t.Fatalf("the change already shown answered again at once: %v", r)
	}
	// A file from before (n in nanoseconds) reads in milliseconds.
	if err := os.WriteFile(osdFile(), []byte(`{"n":1766400000123456789,"kind":"volume","level":3}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if old, _ := readOSD(); old.N != 1766400000123 || int64(float64(old.N)) != old.N {
		t.Fatalf("old file reads as %d", old.N)
	}
}
