package main

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

type fakeItem struct {
	mu      sync.Mutex
	clicked int
	events  []int32
}

func (f *fakeItem) Activate(x, y int32) *dbus.Error {
	f.mu.Lock()
	f.clicked++
	f.mu.Unlock()
	return nil
}

func (f *fakeItem) AboutToShow(id int32) (bool, *dbus.Error) { return false, nil }

func (f *fakeItem) GetLayout(parent, depth int32, props []string) (uint32, menuNode, *dbus.Error) {
	entry := func(id int32, p map[string]dbus.Variant) dbus.Variant {
		return dbus.MakeVariant(menuNode{ID: id, Props: p, Children: []dbus.Variant{}})
	}
	return 1, menuNode{ID: 0, Props: map[string]dbus.Variant{}, Children: []dbus.Variant{
		entry(1, map[string]dbus.Variant{"label": dbus.MakeVariant("_Open Bridge")}),
		entry(2, map[string]dbus.Variant{"type": dbus.MakeVariant("separator")}),
		entry(3, map[string]dbus.Variant{"label": dbus.MakeVariant("<b>Quit</b>"), "enabled": dbus.MakeVariant(false)}),
		entry(4, map[string]dbus.Variant{"label": dbus.MakeVariant("Hidden"), "visible": dbus.MakeVariant(false)}),
	}}, nil
}

func (f *fakeItem) Event(id int32, kind string, data dbus.Variant, ts uint32) *dbus.Error {
	f.mu.Lock()
	f.events = append(f.events, id)
	f.mu.Unlock()
	return nil
}

// On a session bus (dbus-run-session go test ./...): a program registers
// its icon, orOS's page gets it from windows.list's tray list, a click
// activates it, the menu comes as text, an entry's click reaches the
// program, and the icon goes when the program leaves.
func TestTrayIconsOnBus(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("no session bus")
	}
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	serveTray()

	app, err := dbus.SessionBusPrivate()
	must(t, err)
	must(t, app.Auth(nil))
	must(t, app.Hello())
	f := &fakeItem{}
	must(t, app.Export(f, "/StatusNotifierItem", sniItemIface))
	must(t, app.Export(f, "/MenuBar", dbusMenuIface))
	px := make([]byte, 32*32*4)
	for i := 0; i < len(px); i += 4 {
		px[i], px[i+1] = 255, 200 // opaque red
	}
	_, err = prop.Export(app, "/StatusNotifierItem", prop.Map{sniItemIface: {
		"Id":         {Value: "protonmail-bridge"},
		"Title":      {Value: "Proton Mail Bridge"},
		"Status":     {Value: "Active"},
		"Menu":       {Value: dbus.ObjectPath("/MenuBar")},
		"ItemIsMenu": {Value: false},
		"IconName":   {Value: ""},
		"IconPixmap": {Value: []struct {
			W, H int32
			Data []byte
		}{{32, 32, px}}},
	}})
	must(t, err)
	must(t, app.Object(sniWatcherName, sniWatcherPath).Call(sniWatcherName+".RegisterStatusNotifierItem", 0, "/StatusNotifierItem").Err)

	var list []map[string]any
	for i := 0; i < 50 && len(list) == 0; i++ {
		time.Sleep(100 * time.Millisecond)
		_, list = trayForPage()
	}
	if len(list) != 1 || list[0]["title"] != "Proton Mail Bridge" || !strings.HasPrefix(list[0]["icon"].(string), "data:image/png;base64,") {
		t.Fatalf("tray %v", list)
	}
	if _, ok := list[0]["bus"]; ok {
		t.Fatal("the page never sees bus addresses")
	}
	id := list[0]["id"].(string)
	if r := trayCmd(request{Cmd: "tray.activate", ID: id}); r["ok"] != true || r["menu"] == true {
		t.Fatalf("activate %v", r)
	}
	r := trayCmd(request{Cmd: "tray.menu", ID: id})
	items, _ := r["items"].([]map[string]any)
	if r["ok"] != true || len(items) != 3 || items[0]["label"] != "Open Bridge" || items[1]["separator"] != true || items[2]["enabled"] != false || items[2]["label"] != "<b>Quit</b>" {
		t.Fatalf("menu %v", r)
	}
	if r := trayCmd(request{Cmd: "tray.event", ID: id, Value: 1}); r["ok"] != true {
		t.Fatalf("event %v", r)
	}
	if r := trayCmd(request{Cmd: "tray.activate", ID: "nope"}); r["ok"] != false {
		t.Fatalf("unknown id %v", r)
	}
	f.mu.Lock()
	if f.clicked != 1 || len(f.events) != 1 || f.events[0] != 1 {
		t.Fatalf("clicks %d events %v", f.clicked, f.events)
	}
	f.mu.Unlock()
	app.Close()
	for i := 0; i < 60 && len(list) != 0; i++ {
		time.Sleep(100 * time.Millisecond)
		_, list = trayForPage()
	}
	if len(list) != 0 {
		t.Fatalf("still there %v", list)
	}
}

// A named icon is found in Flatpak's exported icons; a name with a path
// in it is never followed.
func TestTrayNamedIcon(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	d := home + "/.local/share/flatpak/exports/share/icons/hicolor/scalable/apps"
	must(t, os.MkdirAll(d, 0o755))
	must(t, os.WriteFile(d+"/com.valvesoftware.Steam.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o644))
	if s := themeIcon("com.valvesoftware.Steam", ""); !strings.HasPrefix(s, "data:image/svg+xml;base64,") {
		t.Fatalf("icon %q", s)
	}
	if s := themeIcon("../../etc/passwd", ""); s != "" {
		t.Fatalf("followed a path: %q", s)
	}
}
