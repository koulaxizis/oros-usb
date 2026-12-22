package main

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A stick put in is told once, in orOS's language; sticks already in at
// the start, internal disks and phones say nothing.
func TestAStickPutInSaysSo(t *testing.T) {
	disk := volume{Path: "/dev/sda2", Label: "Windows", Internal: true}
	phone := volume{Path: "mtp:1-2", Phone: true, USB: true}
	old := volume{Path: "/dev/sdb1", Label: "OLD", USB: true, Size: 8e9}
	fresh, seen := newSticks(nil, []volume{disk, phone, old})
	if len(fresh) != 0 {
		t.Fatalf("the start told %v", fresh)
	}
	stick := volume{Path: "/dev/sdc1", Label: "PHOTOS", USB: true, Size: 32e9}
	fresh, seen = newSticks(seen, []volume{disk, phone, old, stick})
	if len(fresh) != 1 || fresh[0].Path != stick.Path {
		t.Fatalf("new: %v", fresh)
	}
	if fresh, _ = newSticks(seen, []volume{disk, old, stick}); len(fresh) != 0 {
		t.Fatalf("told twice: %v", fresh)
	}
	// out and in again is new again
	_, seen = newSticks(seen, []volume{disk})
	if fresh, _ = newSticks(seen, []volume{stick}); len(fresh) != 1 {
		t.Fatalf("again: %v", fresh)
	}

	n := stickNotice(stick, "el")
	if n.Summary != "Συνδέθηκε USB stick: PHOTOS · 32.0 GB" || !strings.Contains(n.Body, "Τοπικός δίσκος") || n.Key != "usb-/dev/sdc1" {
		t.Fatalf("el: %+v", n)
	}
	if n := stickNotice(volume{Path: "/dev/sdd", Size: 0}, "de"); n.Summary != "USB stick connected" {
		t.Fatalf("de (English since LANG-0), nothing known: %+v", n)
	}
	if n := stickNotice(volume{Path: "/dev/sdd", Model: "SanDisk", Size: 500e6}, "xx"); n.Summary != "USB stick connected: SanDisk · 500 MB" {
		t.Fatalf("en: %+v", n)
	}

	// the watcher hands it to orOS
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	var calls atomic.Int32
	stickVolumes = func() ([]volume, error) {
		if calls.Add(1) == 1 {
			return []volume{old}, nil
		}
		return []volume{old, stick}, nil
	}
	stickLang = func() string { return "en" }
	stickEvery = 10 * time.Millisecond
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { watchSticks(stop); close(done) }()
	var got []notice
	for i := 0; i < 200 && len(got) == 0; i++ {
		time.Sleep(10 * time.Millisecond)
		got = takeNotices()
	}
	close(stop)
	<-done
	if len(got) != 1 || got[0].Summary != "USB stick connected: PHOTOS · 32.0 GB" {
		t.Fatalf("notices: %+v", got)
	}
}
