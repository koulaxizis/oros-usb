package main

// Notifications of the programs on orOS (NOTIF-USB, Chris 2026-12-19:
// «Μέσα στο orOS»). The session had no org.freedesktop.Notifications, so
// every notice of a Flatpak program (through the portal) or of Proton Mail
// Bridge was lost (live test). oros-system idle owns the name for as long
// as the session runs and keeps each notice in a small file in RAM
// ($XDG_RUNTIME_DIR); the System extension's ping takes them (at most
// every 10 s) and hands them to orOS, which shows them in its own
// notification centre (oros notifications.js, switch "Programs on this
// computer"). Plain text only: no body markup, no icons.
//
// A press on the notice in orOS (NOTIF-ACT, Chris 2026-12-23: a press on
// Claude's notice did not open the thread) is the notice's own "default"
// action: the server says it has "actions" (Electron, so Claude desktop,
// and libnotify add the default action only then), a notice that offers
// one carries Act (its slot), and the System extension's notify.act asks
// this process, the name's owner, to send ActionInvoked (gr.oros.Notices
// Act on the same object) and NotificationClosed; the host then brings
// the program's window forward (labwc gives no activation token here).
// Only the default action is ever invoked; other buttons are not shown.
//
// orOS's own notices that the launcher sends to the computer (NOTIF-OS,
// desktop-entry "oros") are dropped here, or they would come back into
// orOS as a program's notice.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	notifyName  = "org.freedesktop.Notifications"
	notifyPath  = "/org/freedesktop/Notifications"
	notifyIface = "org.freedesktop.Notifications"
	// notifyKeep is how many notices wait for orOS at most.
	notifyKeep = 50
)

// notice is one notification as the extension gets it.
type notice struct {
	Key     string `json:"key"`
	App     string `json:"app"`
	Summary string `json:"summary"`
	Body    string `json:"body"`
	// Slot is the notice's id here: a newer text for it replaces the
	// waiting one.
	Slot string `json:"slot"`
	// Act is the slot again when the program offers a default action (a
	// press in orOS invokes it, notify.act); empty otherwise.
	Act string `json:"act,omitempty"`
}

// actsKeep is how many clickable notices are remembered (in this process).
const actsKeep = 200

// pressable is what a press on a notice needs: its D-Bus id, and the
// program, to bring its window forward.
type pressable struct {
	id   uint32
	app  string // the desktop-entry hint, else the app name
	name string
}

// noticesFile holds the notices orOS has not taken yet (in RAM).
func noticesFile() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "oros-notices-"+strconv.Itoa(os.Getuid())+".json")
}

var noticesMu sync.Mutex

func cut(s string, n int) string {
	s = strings.TrimSpace(strings.ToValidUTF8(s, ""))
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// addNotice keeps one notice, the newest notifyKeep at most; a notice that
// replaces an earlier one (replaces_id) takes its place.
func addNotice(n notice) {
	noticesMu.Lock()
	defer noticesMu.Unlock()
	var l []notice
	if b, err := os.ReadFile(noticesFile()); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	out := l[:0]
	for _, x := range l {
		if x.Slot != n.Slot {
			out = append(out, x)
		}
	}
	out = append(out, n)
	if len(out) > notifyKeep {
		out = out[len(out)-notifyKeep:]
	}
	b, _ := json.Marshal(out)
	tmp := noticesFile() + ".new"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, noticesFile())
	}
}

// takeNotices hands the waiting notices over once (the ping).
func takeNotices() []notice {
	p := noticesFile()
	tmp := p + ".taking"
	if os.Rename(p, tmp) != nil {
		return nil
	}
	defer os.Remove(tmp)
	var l []notice
	b, err := os.ReadFile(tmp)
	if err != nil || json.Unmarshal(b, &l) != nil {
		return nil
	}
	return l
}

type notifier struct {
	conn *dbus.Conn
	mu   sync.Mutex
	next uint32
	boot string
	// acts are the clickable notices by slot, oldest first in order.
	acts  map[string]pressable
	order []string
	// emit sends a signal (conn.Emit; tests replace it).
	emit func(name string, args ...interface{}) error
}

func (n *notifier) GetCapabilities() ([]string, *dbus.Error) {
	return []string{"actions", "body", "persistence"}, nil
}

// hasDefault: the actions list (key, label, key, label…) has "default".
func hasDefault(actions []string) bool {
	for i := 0; i+1 < len(actions); i += 2 {
		if actions[i] == "default" {
			return true
		}
	}
	return false
}

// remember keeps a clickable notice, actsKeep at most; a notice that no
// longer offers the action forgets it.
func (n *notifier) remember(slot string, p pressable, on bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.acts == nil {
		n.acts = map[string]pressable{}
	}
	if _, ok := n.acts[slot]; ok {
		for i, s := range n.order {
			if s == slot {
				n.order = append(n.order[:i], n.order[i+1:]...)
				break
			}
		}
		delete(n.acts, slot)
	}
	if !on {
		return
	}
	n.acts[slot] = p
	n.order = append(n.order, slot)
	for len(n.order) > actsKeep {
		delete(n.acts, n.order[0])
		n.order = n.order[1:]
	}
}

// press invokes a remembered notice's default action, once.
func (n *notifier) press(slot string) (pressable, bool) {
	n.mu.Lock()
	p, ok := n.acts[slot]
	n.mu.Unlock()
	if !ok {
		return p, false
	}
	n.remember(slot, p, false)
	emit := n.emit
	if emit == nil && n.conn != nil {
		emit = func(name string, args ...interface{}) error { return n.conn.Emit(notifyPath, name, args...) }
	}
	if emit == nil {
		return p, false
	}
	if emit(notifyIface+".ActionInvoked", p.id, "default") != nil {
		return p, false
	}
	_ = emit(notifyIface+".NotificationClosed", p.id, uint32(2)) // dismissed by the user
	return p, true
}

// noticesActor is the extra interface the host calls on the name's owner.
type noticesActor struct{ n *notifier }

const actIface = "gr.oros.Notices"

// Act presses the notice in slot: whether it went, and the program (its
// desktop entry or name) whose window should come forward.
func (a noticesActor) Act(slot string) (bool, string, string, *dbus.Error) {
	p, ok := a.n.press(slot)
	return ok, p.app, p.name, nil
}

func (n *notifier) GetServerInformation() (string, string, string, string, *dbus.Error) {
	return "orOS", "orOS", "1.0", "1.2", nil
}

func (n *notifier) Notify(app string, replaces uint32, icon, summary, body string, actions []string, hints map[string]dbus.Variant, timeout int32) (uint32, *dbus.Error) {
	n.mu.Lock()
	id := replaces
	if id == 0 {
		n.next++
		id = n.next
	}
	n.mu.Unlock()
	entry := ""
	if v, ok := hints["desktop-entry"]; ok {
		entry, _ = v.Value().(string)
		if entry == "oros" {
			return id, nil // orOS's own notice on its way out (NOTIF-OS)
		}
	}
	slot := n.boot + "-" + strconv.FormatUint(uint64(id), 10)
	nt := notice{
		Slot:    slot,
		Key:     slot + "-" + strconv.FormatInt(time.Now().UnixNano(), 36),
		App:     cut(app, 80),
		Summary: cut(summary, 200),
		Body:    cut(body, 1000),
	}
	if nt.Summary == "" && nt.App == "" {
		return id, nil
	}
	press := hasDefault(actions)
	n.remember(slot, pressable{id: id, app: cut(entry, 120), name: nt.App}, press)
	if press {
		nt.Act = slot
	}
	// orOS gets a new key for each text (it shows each change once); a
	// text still waiting is replaced by the newer one (same slot).
	addNotice(nt)
	return id, nil
}

func (n *notifier) CloseNotification(id uint32) *dbus.Error {
	_ = n.conn.Emit(notifyPath, notifyIface+".NotificationClosed", id, uint32(3))
	return nil
}

// serveNotifications owns org.freedesktop.Notifications for as long as
// oros-system idle runs (nothing changes when the bus or the name is not
// there).
func serveNotifications() {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logf("notify: no session bus: %v", err)
		return
	}
	n := &notifier{conn: conn, boot: strconv.FormatInt(time.Now().Unix(), 36)}
	if err := conn.Export(n, notifyPath, notifyIface); err != nil {
		logf("notify: export: %v", err)
		conn.Close()
		return
	}
	if err := conn.Export(noticesActor{n}, notifyPath, actIface); err != nil {
		logf("notify: export act: %v", err)
	}
	r, err := conn.RequestName(notifyName, dbus.NameFlagDoNotQueue)
	if err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		logf("notify: name not ours (%v, %v)", r, err)
		conn.Close()
		return
	}
}

// actSlot is a press-able slot as Notify makes them ("<boot>-<id>").
var actSlot = regexp.MustCompile(`^[0-9a-z]{1,16}-[0-9]{1,10}$`)

// notifyActOn asks the name's owner (oros-system idle) to press the
// notice; tests replace it.
var notifyActOn = func(slot string) (bool, string, string, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false, "", "", err
	}
	defer conn.Close()
	var ok bool
	var app, name string
	err = conn.Object(notifyName, notifyPath).Call(actIface+".Act", 0, slot).Store(&ok, &app, &name)
	return ok, app, name, err
}

// notifyAct is the extension's notify.act {id: slot}: the program hears
// the press, and its window comes forward when the list has it.
func notifyAct(slot string) reply {
	if !actSlot.MatchString(slot) {
		return reply{"ok": false, "error": "bad notice"}
	}
	ok, app, name, err := notifyActOn(slot)
	if err != nil {
		return fail(err, "")
	}
	if !ok {
		return reply{"ok": false, "error": "gone"}
	}
	shown := false
	_, _ = wlDo(func(list []toplevel) []wlReq {
		t, found := winOfNotice(list, app, name)
		if !found {
			return nil
		}
		shown = true
		if t.Min {
			return []wlReq{{t.id, tlUnsetMinimized}, {t.id, tlActivate}}
		}
		return []wlReq{{t.id, tlActivate}}
	})
	return reply{"ok": true, "shown": shown}
}

// winOfNotice is the program's window: its app id is the notice's desktop
// entry or its name (case aside, "claude" matches "Claude" and
// "claude-desktop"); the active one wins when there are several, else the
// first. orOS's own window never.
func winOfNotice(list []toplevel, entry, name string) (toplevel, bool) {
	var keys []string
	for _, k := range []string{entry, name} {
		if k = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(k), ".desktop")); k != "" {
			keys = append(keys, k)
		}
	}
	var pick []toplevel
	for _, t := range list {
		a := strings.ToLower(t.App)
		if a == "" || isOrosWindow(t, "") {
			continue
		}
		for _, k := range keys {
			if a == k || strings.HasPrefix(a, k+"-") || strings.HasSuffix(a, "."+k) {
				pick = append(pick, t)
				break
			}
		}
	}
	for _, t := range pick {
		if t.Active {
			return t, true
		}
	}
	if len(pick) > 0 {
		return pick[0], true
	}
	return toplevel{}, false
}
