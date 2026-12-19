package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func powerAtFakes(t *testing.T) (*time.Time, *[]string, *[]string, *string) {
	t.Helper()
	now := time.Date(2026, 12, 19, 22, 0, 0, 0, time.UTC)
	boot := "boot-1"
	var started, ran []string
	file := filepath.Join(t.TempDir(), "oros", "data", "power-at.json")
	oldNow, oldFile, oldStart, oldRun, oldBoot, oldHib := powerAtNow, powerAtFile, powerAtStart, powerAtRun, powerAtBoot, powerAtHibernate
	powerAtNow = func() time.Time { return now }
	powerAtFile = func() string { return file }
	powerAtStart = func(tok string) error { started = append(started, tok); return nil }
	powerAtRun = func(a string) error { ran = append(ran, a); return nil }
	powerAtBoot = func() string { return boot }
	powerAtHibernate = func() bool { return false }
	t.Cleanup(func() {
		powerAtNow, powerAtFile, powerAtStart, powerAtRun, powerAtBoot, powerAtHibernate = oldNow, oldFile, oldStart, oldRun, oldBoot, oldHib
	})
	return &now, &started, &ran, &boot
}

func TestShutDownLaterRunsOnceAtItsTime(t *testing.T) {
	now, started, ran, _ := powerAtFakes(t)
	r := handle(request{Cmd: "power.at", Kind: "off", Value: 900})
	if r["ok"] != true || r["action"] != "off" || r["at"] != now.Add(15*time.Minute).UnixMilli() {
		t.Fatalf("power.at: %v", r)
	}
	if r := handle(request{Cmd: "power.timer"}); r["action"] != "off" {
		t.Fatalf("timer: %v", r)
	}
	code := powerWaitMain([]string{(*started)[0]}, func(d time.Duration) {
		if d <= 0 || d > powerAtPoll {
			t.Fatalf("step %v", d)
		}
		*now = now.Add(d)
	})
	if code != 0 || len(*ran) != 1 || (*ran)[0] != "off" {
		t.Fatalf("ran %v %d", *ran, code)
	}
	if _, err := os.Stat(powerAtFile()); !os.IsNotExist(err) {
		t.Fatal("file stays")
	}
}

func TestCancelReplaceAndLateTimersNeverRun(t *testing.T) {
	now, started, ran, boot := powerAtFakes(t)
	handle(request{Cmd: "power.at", Kind: "reboot", Value: 600})
	handle(request{Cmd: "power.at", Kind: "sleep", Value: 600})
	if powerWaitMain([]string{(*started)[0]}, func(time.Duration) { t.Fatal("replaced waiter waits") }) != 0 {
		t.Fatal("code")
	}
	if r := handle(request{Cmd: "power.cancel"}); r["ok"] != true || r["action"] != "" {
		t.Fatalf("cancel %v", r)
	}
	powerWaitMain([]string{(*started)[1]}, func(d time.Duration) { *now = now.Add(d) })
	// Slept through it.
	handle(request{Cmd: "power.at", Kind: "off", Value: 600})
	first := true
	powerWaitMain([]string{(*started)[2]}, func(d time.Duration) {
		if first {
			first = false
			*now = now.Add(time.Hour)
			return
		}
		*now = now.Add(d)
	})
	// Another boot.
	handle(request{Cmd: "power.at", Kind: "off", Value: 600})
	*boot = "boot-2"
	if r := handle(request{Cmd: "power.timer"}); r["action"] != "" {
		t.Fatalf("other boot shows %v", r)
	}
	if len(*ran) != 0 {
		t.Fatalf("ran %v", *ran)
	}
}

func TestShutDownLaterTakesOnlyKnownActionsAndDelays(t *testing.T) {
	_, started, _, _ := powerAtFakes(t)
	for _, req := range []request{
		{Cmd: "power.at", Kind: "off", Value: 30},
		{Cmd: "power.at", Kind: "off", Value: 100000},
		{Cmd: "power.at", Kind: "hibernate", Value: 600},
		{Cmd: "power.at", Kind: "poweroff --force", Value: 600},
	} {
		if r := handle(req); r["ok"] != false {
			t.Fatalf("%+v taken: %v", req, r)
		}
	}
	if len(*started) != 0 {
		t.Fatal("waiter started")
	}
}
