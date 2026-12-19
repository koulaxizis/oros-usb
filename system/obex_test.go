package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

// privateBus is a fresh connection to the test's session bus.
func privateBus(opts ...dbus.ConnOption) (*dbus.Conn, error) {
	c, err := dbus.SessionBusPrivate(opts...)
	if err != nil {
		return nil, err
	}
	if err := c.Auth(nil); err != nil {
		c.Close()
		return nil, err
	}
	if err := c.Hello(); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// fakeObex stands for obexd: one session, one transfer, which the phone
// takes (or refuses).
type fakeObex struct {
	conn    *dbus.Conn
	mu      sync.Mutex
	dest    string
	file    string
	refuse  bool
	removed bool
}

const fakeSession = dbus.ObjectPath("/org/bluez/obex/client/session0")
const fakeTransfer = dbus.ObjectPath("/org/bluez/obex/client/session0/transfer0")

func (f *fakeObex) CreateSession(dest string, args map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	if args["Target"].Value() != "opp" {
		return "", dbus.MakeFailedError(os.ErrInvalid)
	}
	f.mu.Lock()
	f.dest = dest
	f.mu.Unlock()
	return fakeSession, nil
}

func (f *fakeObex) RemoveSession(p dbus.ObjectPath) *dbus.Error {
	f.mu.Lock()
	f.removed = true
	f.mu.Unlock()
	return nil
}

func (f *fakeObex) SendFile(path string) (dbus.ObjectPath, map[string]dbus.Variant, *dbus.Error) {
	f.mu.Lock()
	f.file = path
	f.mu.Unlock()
	st, _ := os.Stat(path)
	size := uint64(st.Size())
	props, err := prop.Export(f.conn, fakeTransfer, prop.Map{"org.bluez.obex.Transfer1": {
		"Status":      {Value: "queued", Emit: prop.EmitTrue},
		"Transferred": {Value: uint64(0), Emit: prop.EmitTrue},
	}})
	if err != nil {
		return "", nil, dbus.MakeFailedError(err)
	}
	go func() {
		time.Sleep(700 * time.Millisecond) // the phone's person says yes
		if f.refuse {
			props.SetMust("org.bluez.obex.Transfer1", "Status", "error")
		} else {
			props.SetMust("org.bluez.obex.Transfer1", "Status", "active")
			props.SetMust("org.bluez.obex.Transfer1", "Transferred", size/2)
			time.Sleep(600 * time.Millisecond)
			props.SetMust("org.bluez.obex.Transfer1", "Transferred", size)
			props.SetMust("org.bluez.obex.Transfer1", "Status", "complete")
		}
		// obexd drops the transfer at once
		f.conn.Export(nil, fakeTransfer, "org.freedesktop.DBus.Properties")
	}()
	return fakeTransfer, map[string]dbus.Variant{}, nil
}

func fakeObexOnBus(t *testing.T) (*fakeObex, *dbus.Conn) {
	t.Helper()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("no session bus")
	}
	c, err := privateBus()
	must(t, err)
	t.Cleanup(func() { c.Close() })
	if r, err := c.RequestName(obexName, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Skip("org.bluez.obex is taken on this bus")
	}
	f := &fakeObex{conn: c}
	must(t, c.Export(f, obexPath, "org.bluez.obex.Client1"))
	must(t, c.Export(f, fakeSession, "org.bluez.obex.ObjectPush1"))
	obexBus = privateBus
	t.Cleanup(func() { obexBus = dbus.ConnectSessionBus; obexBluez = bluezDevice })
	obexBluez = func(mac string) (string, bool) { return "ckMobile", mac == "44:CB:AD:83:7E:2F" }
	return f, c
}

// A file goes to a paired phone; its progress and end are listed; a
// folder, an unpaired device and a refusal do not pass (BT-FILES).
func TestFileGoesToThePhone(t *testing.T) {
	f, _ := fakeObexOnBus(t)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	dir := t.TempDir()
	file := filepath.Join(dir, "photo.jpg")
	must(t, os.WriteFile(file, []byte(strings.Repeat("x", 4000)), 0o600))

	if _, err := btSendStart("44:CB:AD:83:7E:2F", dir, false); err == nil {
		t.Fatal("a folder was sent")
	}
	if _, err := btSendStart("00:11:22:33:44:55", file, false); err == nil || !strings.Contains(err.Error(), "not paired") {
		t.Fatalf("an unpaired device: %v", err)
	}
	if _, err := btSendStart("44:CB:AD:83:7E:2F;rm", file, false); err == nil {
		t.Fatal("a bad address passed")
	}

	if code := btSendRun("a1", "44:CB:AD:83:7E:2F", file, false); code != 0 {
		t.Fatalf("send: %d %+v", code, btSends())
	}
	if f.dest != "44:CB:AD:83:7E:2F" || f.file != file || !f.removed {
		t.Fatalf("obex saw %+v", f)
	}
	l := btSends()
	if len(l) != 1 || l[0].Status != "done" || l[0].Sent != 4000 || l[0].Device != "ckMobile" || l[0].Name != "photo.jpg" {
		t.Fatalf("sends %+v", l)
	}

	if _, err := os.Stat(file); err != nil {
		t.Fatal("a file of the computer was removed")
	}

	// A copy from the orOS disk goes, then it is removed with its folder.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	held := filepath.Join(btOutDir(), "s1", "notes.pdf")
	must(t, os.MkdirAll(filepath.Dir(held), 0o700))
	must(t, os.WriteFile(held, []byte("pdf"), 0o600))
	if code := btSendRun("a0", "44:CB:AD:83:7E:2F", held, true); code != 0 {
		t.Fatalf("send of a copy: %d", code)
	}
	if _, err := os.Stat(filepath.Dir(held)); err == nil {
		t.Fatal("the copy stayed")
	}
	removeSent(file) // outside its folder: nothing happens
	if _, err := os.Stat(file); err != nil {
		t.Fatal("removeSent reached outside its folder")
	}

	f.refuse = true
	if code := btSendRun("a2", "44:CB:AD:83:7E:2F", file, false); code == 0 {
		t.Fatal("a refused send counted as sent")
	}
	if l := btSends(); len(l) != 3 || l[0].ID != "a2" || l[0].Status != "failed" {
		t.Fatalf("sends %+v", l)
	}
}

// A file from a paired phone waits for the yes, lands in Downloads under a
// free plain name and is told to orOS; a no, a stranger and a name with a
// path are handled (BT-FILES).
func TestFileFromThePhoneWaitsForAYes(t *testing.T) {
	_, obexd := fakeObexOnBus(t)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	home := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(home, "Downloads"), 0o755))
	must(t, os.WriteFile(filepath.Join(home, "Downloads", "IMG_1.jpg"), []byte("mine"), 0o600))

	agentConn, err := privateBus()
	must(t, err)
	defer agentConn.Close()
	a := &obexAgent{conn: agentConn, home: home}
	must(t, agentConn.Export(a, obexAgentPath, "org.bluez.obex.Agent1"))

	push := func(dest, name string) (string, error) {
		tr := dbus.ObjectPath("/org/bluez/obex/server/session1/transfer1")
		ss := dbus.ObjectPath("/org/bluez/obex/server/session1")
		obexd.Export(nil, tr, "org.freedesktop.DBus.Properties")
		obexd.Export(nil, ss, "org.freedesktop.DBus.Properties")
		_, err := prop.Export(obexd, tr, prop.Map{"org.bluez.obex.Transfer1": {
			"Name": {Value: name}, "Size": {Value: uint64(2_500_000)}, "Session": {Value: ss},
			"Status": {Value: "complete"},
		}})
		must(t, err)
		_, err = prop.Export(obexd, ss, prop.Map{"org.bluez.obex.Session1": {"Destination": {Value: dest}}})
		must(t, err)
		var path string
		err = obexd.Object(agentConn.Names()[0], obexAgentPath).Call("org.bluez.obex.Agent1.AuthorizePush", 0, tr).Store(&path)
		return path, err
	}
	answer := func(yes bool) {
		go func() {
			for i := 0; i < 100; i++ {
				time.Sleep(30 * time.Millisecond)
				if q := obexAskNow(); q != nil {
					if q.Device != "ckMobile" || q.Size != 2_500_000 || strings.Contains(q.Name, "/") {
						t.Errorf("ask %+v", q)
					}
					obexAnswer(q.ID, yes)
					return
				}
			}
			t.Error("nothing asked")
		}()
	}

	answer(true)
	p, err := push("44:CB:AD:83:7E:2F", "IMG_1.jpg")
	if err != nil || p != filepath.Join(home, "Downloads", "IMG_1 (2).jpg") {
		t.Fatalf("accepted push: %q %v", p, err)
	}
	must(t, os.WriteFile(p, []byte("from the phone"), 0o600)) // obexd writes it
	var got []notice
	for i := 0; i < 50 && len(got) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		got = takeNotices()
	}
	if len(got) != 1 || got[0].Summary != "IMG_1 (2).jpg" || got[0].Body != "ckMobile › Downloads" {
		t.Fatalf("notices %+v", got)
	}

	answer(true)
	if p, err := push("44:CB:AD:83:7E:2F", "../../.bashrc"); err != nil || p != filepath.Join(home, "Downloads", "bashrc") {
		t.Fatalf("a name with a path: %q %v", p, err)
	}

	answer(false)
	if _, err := push("44:CB:AD:83:7E:2F", "x.pdf"); err == nil {
		t.Fatal("a no let the file in")
	}
	if obexAskNow() != nil {
		t.Fatal("the question stayed")
	}
	if _, err := push("00:11:22:33:44:55", "x.pdf"); err == nil {
		t.Fatal("a stranger's file was let in")
	}
	if obexAskNow() != nil {
		t.Fatal("a stranger's file was asked about")
	}
}
