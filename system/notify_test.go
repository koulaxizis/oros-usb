package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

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
	// NOTIF-ACT over the bus: the program hears ActionInvoked "default".
	if err := c.AddMatchSignal(dbus.WithMatchInterface(notifyIface), dbus.WithMatchMember("ActionInvoked")); err != nil {
		t.Fatal(err)
	}
	sig := make(chan *dbus.Signal, 4)
	c.Signal(sig)
	if err := c.Object(notifyName, notifyPath).Call(notifyIface+".Notify", 0, "Claude", uint32(0), "", "Koulaxizis", "Claude: done", []string{"default", "View"}, map[string]dbus.Variant{}, int32(-1)).Store(&id); err != nil {
		t.Fatal(err)
	}
	l := takeNotices()
	if len(l) != 1 || l[0].Act == "" {
		t.Fatalf("clickable %+v", l)
	}
	ok, _, name, err := notifyActOn(l[0].Act)
	if err != nil || !ok || name != "Claude" {
		t.Fatalf("act %v %q %v", ok, name, err)
	}
	select {
	case s := <-sig:
		if len(s.Body) != 2 || s.Body[0] != id || s.Body[1] != "default" {
			t.Fatalf("signal %+v", s.Body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no ActionInvoked")
	}
}

// NOTIF-ACT: a press on a program's notice in orOS is its default action.
// The server offers "actions" (Electron adds the default action only
// then), a notice with one carries Act, a press sends ActionInvoked and
// NotificationClosed once, and the program's window comes forward.
func TestPressOnANoticeOpensItInTheProgram(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	var sent []string
	n := &notifier{boot: "b", emit: func(name string, args ...interface{}) error {
		sent = append(sent, name)
		return nil
	}}
	if caps, _ := n.GetCapabilities(); caps[0] != "actions" {
		t.Fatalf("caps %v", caps)
	}
	id, _ := n.Notify("Claude", 0, "", "Koulaxizis", "Claude: done", []string{"default", "View"}, map[string]dbus.Variant{"desktop-entry": dbus.MakeVariant("claude-desktop")}, -1)
	_, _ = n.Notify("Steam", 0, "", "Downloading", "", []string{"cancel", "Cancel"}, nil, -1)
	l := takeNotices()
	if len(l) != 2 || l[0].Act != "b-1" || l[1].Act != "" {
		t.Fatalf("notices %+v", l)
	}
	if _, ok := n.press("b-2"); ok {
		t.Fatal("a notice without a default action was pressed")
	}
	p, ok := n.press("b-1")
	if !ok || p.id != id || p.app != "claude-desktop" || p.name != "Claude" {
		t.Fatalf("press %+v %v", p, ok)
	}
	if want := []string{notifyIface + ".ActionInvoked", notifyIface + ".NotificationClosed"}; !reflect.DeepEqual(sent, want) {
		t.Fatalf("sent %v", sent)
	}
	if _, ok := n.press("b-1"); ok {
		t.Fatal("pressed twice")
	}
	// a newer text without the action forgets it
	_, _ = n.Notify("Claude", id, "", "x", "", []string{"default", "View"}, nil, -1)
	_, _ = n.Notify("Claude", id, "", "y", "", nil, nil, -1)
	if _, ok := n.press("b-1"); ok {
		t.Fatal("pressed a notice that no longer offers it")
	}
	for i := 0; i < actsKeep+5; i++ {
		_, _ = n.Notify("A", 0, "", "n", "", []string{"default", ""}, nil, -1)
	}
	if len(n.acts) != actsKeep || len(n.order) != actsKeep {
		t.Fatalf("kept %d %d", len(n.acts), len(n.order))
	}
}

func TestNoticeWindowComesForward(t *testing.T) {
	f := &fakeLabwc{wins: testWins}
	startFake(t, f)
	old := notifyActOn
	defer func() { notifyActOn = old }()
	var asked []string
	notifyActOn = func(slot string) (bool, string, string, error) {
		asked = append(asked, slot)
		return slot == "b-1", "", "Claude", nil
	}
	if r := notifyAct("../x"); r["ok"] != false || len(asked) != 0 {
		t.Fatalf("bad slot %v", r)
	}
	if r := handle(request{Cmd: "notify.act", ID: "b-1"}); r["ok"] != true || r["shown"] != true {
		t.Fatal(r)
	}
	if got, want := f.requests(), []string{"Claude 3", "Claude 4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v (unminimize, activate)", got, want)
	}
	if r := notifyAct("b-2"); r["ok"] != false || r["error"] != "gone" {
		t.Fatalf("gone %v", r)
	}
	if _, ok := winOfNotice(testWins, "", "orOS"); ok {
		t.Fatal("orOS's own window")
	}
	if w, ok := winOfNotice(testWins, "org.gimp.GIMP.desktop", ""); !ok || w.App != "org.gimp.GIMP" {
		t.Fatalf("gimp %+v", w)
	}
}
