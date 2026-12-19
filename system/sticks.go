package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// USB-IN (live test 2026-12-19, Chris approved the proposal): a USB stick
// or drive put in showed nothing; it waited in Files › Local disk until
// someone looked there. oros-system idle now looks every few seconds and
// tells orOS's notification centre about each new one: its name, its size
// and where it opens. Sticks already in at the start, the stick orOS runs
// from and phones (they have their own question) say nothing.

var stickEvery = 3 * time.Second

// stickVolumes lists the volumes; a variable so tests can feed their own.
var stickVolumes = listVolumes

// stickLang is the language orOS last opened a program in (soft.go).
var stickLang = func() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return "en"
	}
	b, err := os.ReadFile(programLangFile(home))
	if err != nil {
		return "en"
	}
	return strings.TrimSpace(string(b))
}

func stickSize(n int64) string {
	switch {
	case n >= 1e12:
		return fmt.Sprintf("%.1f TB", float64(n)/1e12)
	case n >= 1e9:
		return fmt.Sprintf("%.1f GB", float64(n)/1e9)
	case n > 0:
		return fmt.Sprintf("%d MB", (n+999999)/1e6)
	}
	return ""
}

// stickNotice says what came in and where it opens, in orOS's language.
func stickNotice(v volume, lang string) notice {
	name := strings.TrimSpace(v.Label)
	if name == "" {
		name = strings.TrimSpace(v.Model)
	}
	summary, body := "USB stick connected", "Open it in Files › Local disk"
	switch {
	case strings.HasPrefix(lang, "el"):
		summary, body = "Συνδέθηκε USB stick", "Ανοίγει στα Αρχεία › Τοπικός δίσκος"
	case strings.HasPrefix(lang, "de"):
		summary, body = "USB-Stick verbunden", "Öffnen unter Dateien › Lokaler Datenträger"
	}
	if s := strings.TrimSpace(strings.Join([]string{name, stickSize(v.Size)}, " · ")); s != "·" {
		summary += ": " + strings.Trim(s, " ·")
	}
	return notice{Key: "usb-" + v.Path, Slot: "usb-" + v.Path, App: "USB", Summary: cut(summary, 120), Body: body}
}

// newSticks returns the USB volumes in vols that were not in seen, and the
// set seen now.
func newSticks(seen map[string]bool, vols []volume) ([]volume, map[string]bool) {
	now := map[string]bool{}
	var fresh []volume
	for _, v := range vols {
		if !v.USB || v.Internal || v.Phone {
			continue
		}
		now[v.Path] = true
		if seen != nil && !seen[v.Path] {
			fresh = append(fresh, v)
		}
	}
	return fresh, now
}

// watchSticks runs until stop closes.
func watchSticks(stop <-chan struct{}) {
	var seen map[string]bool
	t := time.NewTicker(stickEvery)
	defer t.Stop()
	for {
		if vols, err := stickVolumes(); err == nil {
			var fresh []volume
			fresh, seen = newSticks(seen, vols)
			for _, v := range fresh {
				addNotice(stickNotice(v, stickLang()))
			}
		}
		select {
		case <-stop:
			return
		case <-t.C:
		}
	}
}
