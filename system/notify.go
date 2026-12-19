package main

// Notifications of the programs on orOS (NOTIF-USB, Chris 2026-12-19:
// «Μέσα στο orOS»). The session had no org.freedesktop.Notifications, so
// every notice of a Flatpak program (through the portal) or of Proton Mail
// Bridge was lost (live test). oros-system idle owns the name for as long
// as the session runs and keeps each notice in a small file in RAM
// ($XDG_RUNTIME_DIR); the System extension's ping takes them (at most
// every 10 s) and hands them to orOS, which shows them in its own
// notification centre (oros notifications.js, switch "Programs on this
// computer"). Plain text only: no body markup, no icons, no actions.
//
// orOS's own notices that the launcher sends to the computer (NOTIF-OS,
// desktop-entry "oros") are dropped here, or they would come back into
// orOS as a program's notice.

import (
	"encoding/json"
	"os"
	"path/filepath"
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
}

func (n *notifier) GetCapabilities() ([]string, *dbus.Error) {
	return []string{"body", "persistence"}, nil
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
	if v, ok := hints["desktop-entry"]; ok {
		if s, _ := v.Value().(string); s == "oros" {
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
	r, err := conn.RequestName(notifyName, dbus.NameFlagDoNotQueue)
	if err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		logf("notify: name not ours (%v, %v)", r, err)
		conn.Close()
		return
	}
}
