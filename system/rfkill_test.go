package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func fakeRadio(t *testing.T, dir, name, typ, soft, hard string) {
	t.Helper()
	d := filepath.Join(dir, name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	for f, v := range map[string]string{"name": name + "-dev", "type": typ, "soft": soft, "hard": hard} {
		if err := os.WriteFile(filepath.Join(d, f), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestBluetoothBlockedByTheLaptopIsLifted: a soft block (left by the last
// system, or ideapad_laptop) is lifted through /dev/rfkill before "power
// on"; a hard block (the wireless key) says so instead (beta.14 report).
func TestBluetoothBlockedByTheLaptopIsLifted(t *testing.T) {
	sys, dev := t.TempDir(), filepath.Join(t.TempDir(), "rfkill")
	oldSys, oldDev := rfkillSys, rfkillDev
	rfkillSys, rfkillDev = sys, dev
	t.Cleanup(func() { rfkillSys, rfkillDev = oldSys, oldDev })

	fakeRadio(t, sys, "rfkill0", "wlan", "0", "0")
	fakeRadio(t, sys, "rfkill1", "bluetooth", "1", "0")
	if err := os.WriteFile(dev, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if soft, hard := btBlocked(); !soft || hard {
		t.Fatalf("blocked = %v %v, want soft only", soft, hard)
	}
	// The kernel lifts the block when the event arrives; here the test does.
	go func() {
		for {
			if b, _ := os.ReadFile(dev); len(b) > 0 {
				_ = os.WriteFile(filepath.Join(sys, "rfkill1", "soft"), []byte("0\n"), 0o644)
				return
			}
		}
	}()
	if err := btUnblock(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(dev)
	if !bytes.Equal(b, []byte{0, 0, 0, 0, 2, 3, 0, 0}) {
		t.Fatalf("event = %v", b)
	}

	fakeRadio(t, sys, "rfkill2", "bluetooth", "0", "1")
	if err := btUnblock(); err != errBTHard {
		t.Fatalf("hard block: %v", err)
	}
	if r := rfkillReport(); !bytes.Contains([]byte(r), []byte("bluetooth rfkill2-dev soft=false hard=true")) {
		t.Fatalf("report:\n%s", r)
	}
}

// TestBluetoothLeftOnComesBackOn: the switch the person set is kept; at
// the next session a soft block from the firmware is lifted and the radio
// powered on, only when it was left on (BT-KEEP, beta.15 live test).
func TestBluetoothLeftOnComesBackOn(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := os.MkdirAll(filepath.Join(os.Getenv("HOME"), "oros", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	sys, dev := t.TempDir(), filepath.Join(t.TempDir(), "rfkill")
	oldSys, oldDev, oldOn := rfkillSys, rfkillDev, btPowerOn
	rfkillSys, rfkillDev = sys, dev
	powered := 0
	btPowerOn = func() error { powered++; return nil }
	t.Cleanup(func() { rfkillSys, rfkillDev, btPowerOn = oldSys, oldDev, oldOn })
	fakeRadio(t, sys, "rfkill1", "bluetooth", "0", "0")

	btRestore(2, 0) // no choice yet: nothing
	saveBTWant(false)
	btRestore(2, 0) // left off: nothing
	if powered != 0 {
		t.Fatalf("powered %d times without being left on", powered)
	}
	saveBTWant(true)
	btRestore(2, 0)
	if powered != 1 {
		t.Fatalf("powered %d times, want 1", powered)
	}
	fakeRadio(t, sys, "rfkill1", "bluetooth", "0", "1")
	btRestore(2, 0) // the key blocks it: left to the person
	if powered != 1 {
		t.Fatalf("powered through a hard block")
	}
}
