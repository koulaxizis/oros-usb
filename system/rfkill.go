package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Radio switches (rfkill). A laptop can keep Bluetooth blocked from the
// last system it ran, or from its wireless key: bluetoothd then refuses
// "power on" ("Blocked through rfkill"), and the switch in the System
// panel did nothing (orOS USB beta.14 report, 2026-12-16, a Lenovo whose
// ideapad_laptop driver kept Bluetooth blocked). A soft block is lifted
// through /dev/rfkill (the person at the seat may write it, logind's
// uaccess rule); a hard block is the key or switch itself, which only the
// person can change. The image has no rfkill program, so the report reads
// /sys/class/rfkill too.

var (
	rfkillSys = "/sys/class/rfkill"
	rfkillDev = "/dev/rfkill"
)

type rfkillState struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Soft bool   `json:"soft"`
	Hard bool   `json:"hard"`
}

func rfkillList() []rfkillState {
	dirs, _ := filepath.Glob(filepath.Join(rfkillSys, "rfkill*"))
	var out []rfkillState
	for _, d := range dirs {
		read := func(f string) string {
			b, _ := os.ReadFile(filepath.Join(d, f))
			return strings.TrimSpace(string(b))
		}
		out = append(out, rfkillState{Name: read("name"), Type: read("type"), Soft: read("soft") == "1", Hard: read("hard") == "1"})
	}
	return out
}

// btBlocked tells whether any Bluetooth radio is blocked, and how.
func btBlocked() (soft, hard bool) {
	for _, s := range rfkillList() {
		if s.Type == "bluetooth" {
			soft = soft || s.Soft
			hard = hard || s.Hard
		}
	}
	return
}

// rfkillBTEvent is struct rfkill_event (linux/rfkill.h, 8 bytes): idx 0,
// type RFKILL_TYPE_BLUETOOTH (2), op RFKILL_OP_CHANGE_ALL (3), soft 0.
var rfkillBTEvent = []byte{0, 0, 0, 0, 2, 3, 0, 0}

var errBTHard = errors.New("bt-hard")

// btUnblock lifts a soft block on every Bluetooth radio and waits until
// the kernel shows it lifted. A hard block is errBTHard.
func btUnblock() error {
	soft, hard := btBlocked()
	if hard {
		return errBTHard
	}
	if !soft {
		return nil
	}
	f, err := os.OpenFile(rfkillDev, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("unblock Bluetooth: %w", err)
	}
	_, err = f.Write(rfkillBTEvent)
	f.Close()
	if err != nil {
		return fmt.Errorf("unblock Bluetooth: %w", err)
	}
	for i := 0; i < 20; i++ {
		soft, hard = btBlocked()
		if hard {
			return errBTHard
		}
		if !soft {
			// bluetoothd sees the radio come back a moment later.
			time.Sleep(300 * time.Millisecond)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("unblock Bluetooth: still blocked")
}

// rfkillReport is the report's view of the radio switches.
func rfkillReport() string {
	l := rfkillList()
	if len(l) == 0 {
		return "(no radio switches)\n"
	}
	var b strings.Builder
	for _, s := range l {
		fmt.Fprintf(&b, "%s %s soft=%v hard=%v\n", s.Type, s.Name, s.Soft, s.Hard)
	}
	return b.String()
}
