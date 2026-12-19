package main

// Pairing from the other side (BT-VIS, live test 2026-12-19): a phone could
// not find the computer, because orOS never made it visible
// ("discoverable"), and nothing answered a pairing the phone started (the
// code to compare had nowhere to show). While "Find devices" runs, the
// System panel now asks for a visible window (bt.visible): a helper of its
// own ("oros-system bt-visible", the host itself lives for one message
// only) makes the adapter visible and pairable for btVisibleFor, and
// answers pairings as a BlueZ agent (org.bluez.Agent1, DisplayYesNo). Every
// pairing waits for the person: the helper writes the device's name and
// the code into a small file in RAM, the panel shows them (bt.ask) and
// answers yes or no (bt.answer). No answer in time is a no. A device that
// paired is trusted, so it comes back by itself. When the window ends the
// adapter is no longer visible and the agent leaves.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	bluezName      = "org.bluez"
	btAgentPath    = dbus.ObjectPath("/org/oros/btagent")
	btAgentIface   = "org.bluez.Agent1"
	btVisibleFor   = 3 * time.Minute
	btAnswerWithin = 50 * time.Second
)

var (
	// btBus is the bus BlueZ is on (a test's own bus in tests).
	btBus = dbus.ConnectSystemBus
	// btAdapterPath is the adapter the window opens.
	btAdapterPath = dbus.ObjectPath("/org/bluez/hci0")
)

// btAsk is a pairing that waits for the person.
type btAsk struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Passkey string `json:"passkey,omitempty"`
}

func btFile(kind string) string {
	return runtimeFile("oros-bt-" + kind + "-" + strconv.Itoa(os.Getuid()))
}

// btVisibleUntil is when the open window ends (zero when none is open).
func btVisibleUntil() time.Time {
	b, err := os.ReadFile(btFile("visible"))
	if err != nil {
		return time.Time{}
	}
	sec, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return time.Time{}
	}
	t := time.Unix(sec, 0)
	if time.Now().After(t) {
		return time.Time{}
	}
	return t
}

// btVisible starts the helper, unless a window is open already.
func btVisible() reply {
	if present, _ := btAdapter(); !present {
		return reply{"ok": false, "error": "no Bluetooth"}
	}
	name := ""
	if out, err := runFor(5*time.Second, "bluetoothctl", "show"); err == nil {
		for _, line := range strings.Split(cleanBT(out), "\n") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(line), "Alias:"); ok {
				name = strings.TrimSpace(v)
			}
		}
	}
	if until := btVisibleUntil(); !until.IsZero() {
		return reply{"ok": true, "name": name, "until": until.Unix()}
	}
	self, err := os.Executable()
	if err != nil {
		return fail(err, "")
	}
	cmd := exec.Command(self, "bt-visible")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile("bluetooth-visible.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true, "name": name, "until": time.Now().Add(btVisibleFor).Unix()}
}

// btAskNow is the pairing waiting for an answer, if any.
func btAskNow() reply {
	res := reply{"ok": true, "visible": !btVisibleUntil().IsZero()}
	if b, err := os.ReadFile(btFile("ask")); err == nil {
		var a btAsk
		if json.Unmarshal(b, &a) == nil && a.ID != "" {
			res["ask"] = a
		}
	}
	if b, err := os.ReadFile(btFile("paired")); err == nil {
		res["paired"] = strings.TrimSpace(string(b))
	}
	return res
}

// btAnswer passes the person's yes or no to the waiting pairing.
func btAnswer(id string, yes bool) reply {
	if id == "" || strings.ContainsAny(id, "/\n") {
		return reply{"ok": false, "error": "no pairing"}
	}
	v := "no"
	if yes {
		v = "yes"
	}
	if err := os.WriteFile(btFile("answer"), []byte(id+" "+v), 0o600); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true}
}

// btAgent answers BlueZ for the length of the window.
type btAgent struct {
	conn *dbus.Conn
	seq  int
}

var errRejected = dbus.NewError("org.bluez.Error.Rejected", []interface{}{"not allowed"})

func (a *btAgent) deviceName(dev dbus.ObjectPath) string {
	v, err := a.conn.Object(bluezName, dev).GetProperty("org.bluez.Device1.Alias")
	if s, ok := v.Value().(string); err == nil && ok && s != "" {
		return cut(s, 80)
	}
	return "?"
}

// ask shows a pairing in the panel and waits for its answer.
func (a *btAgent) ask(dev dbus.ObjectPath, passkey string) *dbus.Error {
	a.seq++
	id := strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.Itoa(a.seq)
	b, _ := json.Marshal(btAsk{ID: id, Name: a.deviceName(dev), Passkey: passkey})
	_ = os.Remove(btFile("answer"))
	if err := os.WriteFile(btFile("ask"), b, 0o600); err != nil {
		return errRejected
	}
	defer os.Remove(btFile("ask"))
	for end := time.Now().Add(btAnswerWithin); time.Now().Before(end); time.Sleep(300 * time.Millisecond) {
		ans, err := os.ReadFile(btFile("answer"))
		if err != nil {
			continue
		}
		f := strings.Fields(string(ans))
		if len(f) != 2 || f[0] != id {
			continue
		}
		_ = os.Remove(btFile("answer"))
		if f[1] != "yes" {
			return errRejected
		}
		// trusted: it comes back by itself next time
		_ = a.conn.Object(bluezName, dev).SetProperty("org.bluez.Device1.Trusted", dbus.MakeVariant(true))
		_ = os.WriteFile(btFile("paired"), []byte(id), 0o600)
		return nil
	}
	return errRejected
}

func (a *btAgent) Release() *dbus.Error { return nil }
func (a *btAgent) Cancel() *dbus.Error  { _ = os.Remove(btFile("ask")); return nil }

func (a *btAgent) RequestConfirmation(dev dbus.ObjectPath, passkey uint32) *dbus.Error {
	return a.ask(dev, fmt.Sprintf("%06d", passkey))
}

func (a *btAgent) RequestAuthorization(dev dbus.ObjectPath) *dbus.Error {
	return a.ask(dev, "")
}

// Old devices that want a PIN typed here are paired from this side
// (bt.pair) instead.
func (a *btAgent) RequestPinCode(dev dbus.ObjectPath) (string, *dbus.Error) {
	return "", errRejected
}

func (a *btAgent) RequestPasskey(dev dbus.ObjectPath) (uint32, *dbus.Error) {
	return 0, errRejected
}

func (a *btAgent) DisplayPinCode(dev dbus.ObjectPath, pin string) *dbus.Error {
	return a.ask(dev, cut(pin, 16))
}

func (a *btAgent) DisplayPasskey(dev dbus.ObjectPath, passkey uint32, entered uint16) *dbus.Error {
	return nil
}

// AuthorizeService lets in only devices that are paired already.
func (a *btAgent) AuthorizeService(dev dbus.ObjectPath, uuid string) *dbus.Error {
	v, err := a.conn.Object(bluezName, dev).GetProperty("org.bluez.Device1.Paired")
	if p, ok := v.Value().(bool); err == nil && ok && p {
		return nil
	}
	return errRejected
}

// btVisibleMain is "oros-system bt-visible": one window, then it ends.
func btVisibleMain(window time.Duration) int {
	lock, err := os.OpenFile(btFile("lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return 1
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return 0 // a window is open already
	}
	conn, err := btBus()
	if err != nil {
		logf("bt-visible: no system bus: %v", err)
		return 1
	}
	defer conn.Close()
	a := &btAgent{conn: conn}
	if err := conn.Export(a, btAgentPath, btAgentIface); err != nil {
		logf("bt-visible: export: %v", err)
		return 1
	}
	mgr := conn.Object(bluezName, "/org/bluez")
	if c := mgr.Call("org.bluez.AgentManager1.RegisterAgent", 0, btAgentPath, "DisplayYesNo"); c.Err != nil {
		logf("bt-visible: register agent: %v", c.Err)
		return 1
	}
	defer mgr.Call("org.bluez.AgentManager1.UnregisterAgent", 0, btAgentPath)
	_ = mgr.Call("org.bluez.AgentManager1.RequestDefaultAgent", 0, btAgentPath).Err

	ad := conn.Object(bluezName, btAdapterPath)
	set := func(prop string, v interface{}) {
		if err := ad.SetProperty("org.bluez.Adapter1."+prop, dbus.MakeVariant(v)); err != nil {
			logf("bt-visible: %s: %v", prop, err)
		}
	}
	secs := uint32(window / time.Second)
	set("PairableTimeout", secs)
	set("Pairable", true)
	set("DiscoverableTimeout", secs)
	set("Discoverable", true)
	until := time.Now().Add(window)
	_ = os.WriteFile(btFile("visible"), []byte(strconv.FormatInt(until.Unix(), 10)), 0o600)
	_ = os.Remove(btFile("paired"))
	defer os.Remove(btFile("visible"))
	time.Sleep(time.Until(until))
	set("Discoverable", false)
	return 0
}
