package main

import (
	"os"
	"strings"
	"testing"
)

const ppdList = `  performance:
    CpuDriver:	intel_pstate
    PlatformDriver:	platform_profile
    Degraded:   no

* balanced:
    CpuDriver:	intel_pstate
    PlatformDriver:	platform_profile

  power-saver:
    CpuDriver:	intel_pstate
    PlatformDriver:	platform_profile
`

func TestParseProfiles(t *testing.T) {
	c, a := parseProfiles(ppdList)
	if strings.Join(c, ",") != "power-saver,balanced,performance" || a != "balanced" {
		t.Fatalf("%v %q", c, a)
	}
	// Without performance (no driver for it) only two are offered.
	c, a = parseProfiles("* balanced:\n    CpuDriver:\tamd_pstate\n\n  power-saver:\n    CpuDriver:\tamd_pstate\n")
	if strings.Join(c, ",") != "power-saver,balanced" || a != "balanced" {
		t.Fatalf("%v %q", c, a)
	}
}

func TestPowerSaverReturnsToTheChoice(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cur := "balanced"
	var sets []string
	old := powerCtl
	powerCtl = func(args ...string) (string, error) {
		switch args[0] {
		case "get":
			return cur + "\n", nil
		case "set":
			cur = args[1]
			sets = append(sets, args[1])
		case "list":
			return ppdList, nil
		}
		return "", nil
	}
	defer func() { powerCtl = old }()

	if r := powerProfileSet("performance"); r["ok"] != true || cur != "performance" {
		t.Fatalf("set: %v", r)
	}
	powerSaver(true)
	if cur != "power-saver" {
		t.Fatal("saver on")
	}
	powerSaver(false)
	if cur != "performance" {
		t.Fatalf("saver off returns to the choice, got %q", cur)
	}
	// Off while something else is active changes nothing.
	n := len(sets)
	powerSaver(false)
	if len(sets) != n {
		t.Fatal("saver off with no saver active changed the profile")
	}
	// A person who chose Energy saver keeps it when orOS's saver ends.
	powerProfileSet("power-saver")
	powerSaver(false)
	if cur != "power-saver" {
		t.Fatalf("chosen saver lost: %q", cur)
	}
	if r := powerProfileSet("turbo"); r["ok"] == true {
		t.Fatal("unknown profile taken")
	}
	if _, err := os.Stat(powerFile()); err != nil {
		t.Fatal("choice not kept")
	}
}

// The Internet window shares the orOS window's browser, so oros-session
// must start Chromium with the same features webArgs passes (VAAPI-1).
func TestBrowserFeaturesMatchSession(t *testing.T) {
	sess, err := os.ReadFile("../config/includes.chroot/usr/local/bin/oros-session")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sess), "\nFEATURES=\""+browserFeatures+"\"\n") {
		t.Fatalf("oros-session FEATURES differs from browserFeatures %q", browserFeatures)
	}
	if !strings.Contains(strings.Join(webArgs("/home/oros", "https://duckduckgo.com/"), " "), "--enable-features="+browserFeatures) {
		t.Fatal("webArgs lacks the features")
	}
}

// The person's profile comes back at every start (the live system forgets
// power-profiles-daemon's own state).
func TestPowerProfileComesBackAtStart(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cur := "balanced"
	var sets []string
	old := powerCtl
	defer func() { powerCtl = old }()
	powerCtl = func(args ...string) (string, error) {
		if args[0] == "get" {
			return cur + "\n", nil
		}
		sets = append(sets, args[1])
		cur = args[1]
		return "", nil
	}
	powerRestore() // nothing chosen yet
	if len(sets) != 0 {
		t.Fatalf("set %v", sets)
	}
	if err := writePowerSettings(powerSettings{Profile: "performance"}); err != nil {
		t.Fatal(err)
	}
	powerRestore()
	powerRestore() // already there: no second set
	if strings.Join(sets, ",") != "performance" {
		t.Fatalf("set %v", sets)
	}
}
