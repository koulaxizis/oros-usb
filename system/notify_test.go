package main

import (
	"os"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

// Programs' notices wait in RAM until the ping takes them, once; orOS's
// own notices on their way out (NOTIF-OS) never come back in.
func TestProgramNoticesReachOrOSOnce(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	n := &notifier{boot: "b"}
	if _, err := n.Notify("Proton Mail Bridge", 0, "", "New mail", "From: <b>x</b>", nil, nil, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Notify("orOS", 0, "", "Reminder", "x", nil, map[string]dbus.Variant{"desktop-entry": dbus.MakeVariant("oros")}, -1); err != nil {
		t.Fatal(err)
	}
	id, _ := n.Notify("Steam", 0, "", "Downloading", "", nil, nil, -1)
	if _, err := n.Notify("Steam", id, "", "Download done", "", nil, nil, -1); err != nil {
		t.Fatal(err)
	}
	_, _ = n.Notify("itch", 0, "", strings.Repeat("é", 300), "", nil, nil, -1)
	for i := 0; i < notifyKeep+5; i++ {
		_, _ = n.Notify("", 0, "", "", "", nil, nil, -1) // nothing to show
	}
	l := takeNotices()
	if len(l) != 3 {
		t.Fatalf("notices %+v", l)
	}
	if l[0].App != "Proton Mail Bridge" || l[0].Body != "From: <b>x</b>" {
		t.Fatalf("first %+v", l[0])
	}
	// the newer Steam text replaced the waiting one
	if l[1].Summary != "Download done" || len([]rune(l[2].Summary)) != 200 {
		t.Fatalf("steam, itch %+v", l[1:])
	}
	if again := takeNotices(); len(again) != 0 {
		t.Fatalf("taken twice: %+v", again)
	}
	if _, err := os.Stat(noticesFile()); err == nil {
		t.Fatal("file left behind")
	}
	for i := 0; i < notifyKeep+10; i++ {
		_, _ = n.Notify("App", 0, "", "n", "", nil, nil, -1)
	}
	if l := takeNotices(); len(l) != notifyKeep {
		t.Fatalf("kept %d", len(l))
	}
}

// On a session bus (dbus-run-session go test ./...): notify-send's call
// lands in the list.
func TestNotificationsOnBus(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("no session bus")
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	serveNotifications()
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	var id uint32
	if err := c.Object(notifyName, notifyPath).Call(notifyIface+".Notify", 0, "itch", uint32(0), "", "Game ready", "", []string{}, map[string]dbus.Variant{}, int32(-1)).Store(&id); err != nil || id == 0 {
		t.Fatalf("notify %d %v", id, err)
	}
	if l := takeNotices(); len(l) != 1 || l[0].App != "itch" || l[0].Summary != "Game ready" {
		t.Fatalf("notices %+v", l)
	}
}
