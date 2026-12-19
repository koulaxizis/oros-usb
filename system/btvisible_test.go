package main

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

// fakeBlueZ stands for bluetoothd: it keeps the agent that registers.
type fakeBlueZ struct {
	mu    sync.Mutex
	agent string
	path  dbus.ObjectPath
	cap   string
}

func (f *fakeBlueZ) RegisterAgent(sender dbus.Sender, path dbus.ObjectPath, capability string) *dbus.Error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.agent, f.path, f.cap = string(sender), path, capability
	return nil
}
func (f *fakeBlueZ) UnregisterAgent(path dbus.ObjectPath) *dbus.Error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.agent = ""
	return nil
}
func (f *fakeBlueZ) RequestDefaultAgent(path dbus.ObjectPath) *dbus.Error { return nil }

func (f *fakeBlueZ) registered() (string, dbus.ObjectPath, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.agent, f.path, f.cap
}

// A phone pairs with the computer: the computer is visible while the
// window is open, the code waits for the person's yes, a no refuses, the
// paired phone is trusted and the computer hides again afterwards (BT-VIS).
func TestPhonePairsWithTheComputer(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("no session bus")
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	bz, err := dbus.SessionBusPrivate()
	must(t, err)
	defer bz.Close()
	must(t, bz.Auth(nil))
	must(t, bz.Hello())
	if r, err := bz.RequestName(bluezName, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Skip("org.bluez is taken on this bus")
	}
	f := &fakeBlueZ{}
	must(t, bz.Export(f, "/org/bluez", "org.bluez.AgentManager1"))
	adapter, err := prop.Export(bz, btAdapterPath, prop.Map{"org.bluez.Adapter1": {
		"Discoverable":        {Value: false, Writable: true},
		"DiscoverableTimeout": {Value: uint32(180), Writable: true},
		"Pairable":            {Value: false, Writable: true},
		"PairableTimeout":     {Value: uint32(0), Writable: true},
	}})
	must(t, err)
	phone := dbus.ObjectPath("/org/bluez/hci0/dev_44_CB_AD_83_7E_2F")
	dev, err := prop.Export(bz, phone, prop.Map{"org.bluez.Device1": {
		"Alias":   {Value: "ckMobile"},
		"Paired":  {Value: false},
		"Trusted": {Value: false, Writable: true},
	}})
	must(t, err)

	defer func() { btBus = dbus.ConnectSystemBus }()
	btBus = func(opts ...dbus.ConnOption) (*dbus.Conn, error) {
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

	done := make(chan int)
	go func() { done <- btVisibleMain(5 * time.Second) }()
	for i := 0; i < 50 && btVisibleUntil().IsZero(); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if btVisibleUntil().IsZero() {
		t.Fatal("the window did not open")
	}
	agent, path, capability := f.registered()
	if agent == "" || path != btAgentPath || capability != "DisplayYesNo" {
		t.Fatalf("agent %q %q %q", agent, path, capability)
	}
	if v, _ := adapter.Get("org.bluez.Adapter1", "Discoverable"); v.Value() != true {
		t.Fatal("the computer is not visible")
	}
	if v, _ := adapter.Get("org.bluez.Adapter1", "Pairable"); v.Value() != true {
		t.Fatal("the computer is not pairable")
	}
	if r := btAskNow(); r["visible"] != true || r["ask"] != nil {
		t.Fatalf("ask before any pairing %v", r)
	}

	// The phone asks; the person compares the code and says yes.
	confirm := func(answer bool) *dbus.Error {
		call := make(chan *dbus.Call, 1)
		bz.Object(agent, btAgentPath).Go(btAgentIface+".RequestConfirmation", 0, call, phone, uint32(7638))
		var a btAsk
		for i := 0; i < 100; i++ {
			time.Sleep(30 * time.Millisecond)
			if x, ok := btAskNow()["ask"].(btAsk); ok {
				a = x
				break
			}
		}
		if a.Name != "ckMobile" || a.Passkey != "007638" {
			t.Fatalf("ask %+v", a)
		}
		if r := btAnswer(a.ID+"x", true); r["ok"] != true {
			t.Fatalf("answer %v", r)
		}
		time.Sleep(400 * time.Millisecond)
		select {
		case <-call:
			t.Fatal("another pairing's answer was taken")
		default:
		}
		btAnswer(a.ID, answer)
		select {
		case c := <-call:
			if c.Err == nil {
				return nil
			}
			if e, ok := c.Err.(dbus.Error); ok {
				return &e
			}
			return &dbus.Error{Name: c.Err.Error()}
		case <-time.After(5 * time.Second):
			t.Fatal("no answer reached BlueZ")
		}
		return nil
	}
	if err := confirm(false); err == nil || err.Name != "org.bluez.Error.Rejected" {
		t.Fatalf("a no must refuse: %v", err)
	}
	if v, _ := dev.Get("org.bluez.Device1", "Trusted"); v.Value() != false {
		t.Fatal("a refused phone is trusted")
	}
	if err := confirm(true); err != nil {
		t.Fatalf("a yes must pair: %v", err)
	}
	if v, _ := dev.Get("org.bluez.Device1", "Trusted"); v.Value() != true {
		t.Fatal("the paired phone is not trusted")
	}
	if r := btAskNow(); r["paired"] == "" || r["ask"] != nil {
		t.Fatalf("after the yes %v", r)
	}

	// A device that is not paired gets no service.
	if err := bz.Object(agent, btAgentPath).Call(btAgentIface+".AuthorizeService", 0, phone, "0000110a-0000-1000-8000-00805f9b34fb").Err; err == nil {
		t.Fatal("an unpaired device got a service")
	}

	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the window did not end")
	}
	if v, _ := adapter.Get("org.bluez.Adapter1", "Discoverable"); v.Value() != false {
		t.Fatal("the computer is still visible")
	}
	if a, _, _ := f.registered(); a != "" {
		t.Fatal("the agent stayed")
	}
	if !btVisibleUntil().IsZero() {
		t.Fatal("the window is still marked open")
	}
}
