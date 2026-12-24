package main

import (
	"encoding/binary"
	"encoding/xml"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// fakeLabwc is a compositor that speaks just enough Wayland for
// wayland.go: the registry, sync, wl_seat and the foreign-toplevel
// manager with fixed windows. It records the requests on the windows.
type fakeLabwc struct {
	wins    []toplevel
	noList  bool
	mu      sync.Mutex
	got     []string // "<app> <op>" for every request on a window
	seatArg []uint32
}

func (f *fakeLabwc) serve(t *testing.T, c net.Conn) {
	defer c.Close()
	send := func(obj uint32, op uint16, args wlArgs) {
		msg := make([]byte, 8)
		binary.LittleEndian.PutUint32(msg, obj)
		binary.LittleEndian.PutUint32(msg[4:], uint32(8+len(args))<<16|uint32(op))
		c.Write(append(msg, args...))
	}
	var registry, seat uint32
	ids := map[uint32]int{} // server's window ids -> index
	for {
		var h [8]byte
		if _, err := io.ReadFull(c, h[:]); err != nil {
			return
		}
		obj := binary.LittleEndian.Uint32(h[:])
		so := binary.LittleEndian.Uint32(h[4:])
		body := make([]byte, so>>16-8)
		if _, err := io.ReadFull(c, body); err != nil {
			return
		}
		op := uint16(so & 0xffff)
		r := &wlReader{b: body}
		switch {
		case obj == 1 && op == 1: // get_registry
			registry = r.u32()
			send(registry, 0, wlArgs{}.u32(1).str("wl_compositor").u32(6))
			send(registry, 0, wlArgs{}.u32(2).str("wl_seat").u32(9))
			if !f.noList {
				send(registry, 0, wlArgs{}.u32(3).str(foreignIface).u32(3))
			}
		case obj == 1 && op == 0: // sync
			cb := r.u32()
			send(cb, 0, wlArgs{}.u32(7))
			send(1, 1, wlArgs{}.u32(cb))
		case obj == registry && op == 0: // bind
			name := r.u32()
			r.str()
			r.u32()
			id := r.u32()
			if name == 2 {
				seat = id
			}
			if name != 3 {
				continue
			}
			for i, w := range f.wins {
				sid := uint32(0xff000000 + i)
				ids[sid] = i
				send(id, 0, wlArgs{}.u32(sid))
				send(sid, 0, wlArgs{}.str(w.Title))
				send(sid, 1, wlArgs{}.str(w.App))
				var st wlArgs
				for v, on := range []bool{w.Max, w.Min, w.Active, w.Full} {
					if on {
						st = st.u32(uint32(v))
					}
				}
				send(sid, 4, wlArgs{}.u32(uint32(len(st))).append(st))
				send(sid, 5, nil)
			}
		default:
			if i, ok := ids[obj]; ok {
				f.mu.Lock()
				f.got = append(f.got, f.wins[i].App+" "+string(rune('0'+op)))
				if op == tlActivate {
					f.seatArg = append(f.seatArg, r.u32())
				}
				f.mu.Unlock()
				if seat == 0 && op == tlActivate {
					t.Errorf("activate before the seat was bound")
				}
			}
		}
	}
}

func (a wlArgs) append(b wlArgs) wlArgs { return append(a, b...) }

func startFake(t *testing.T, f *fakeLabwc) {
	t.Helper()
	dir := t.TempDir()
	sock := filepath.Join(dir, "wayland-test")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	t.Setenv("WAYLAND_DISPLAY", sock)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go f.serve(t, c)
		}
	}()
}

func (f *fakeLabwc) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.got...)
}

var testWins = []toplevel{
	{App: "chrome-localhost__-Default", Title: "Notes · orOS"},
	{App: "Claude", Title: "Claude", Min: true},
	{App: "chromium", Title: "DuckDuckGo - Chromium", Max: true},
	{App: "org.gimp.GIMP", Title: "GNU Image Manipulation Program", Max: true, Active: true},
}

func TestWaylandListsWindows(t *testing.T) {
	f := &fakeLabwc{wins: testWins}
	startFake(t, f)
	list, err := wlWindows(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 4 {
		t.Fatalf("got %d windows", len(list))
	}
	for i, w := range list {
		w.id = 0
		if !reflect.DeepEqual(w, testWins[i]) {
			t.Errorf("window %d: got %+v, want %+v", i, w, testWins[i])
		}
	}
	if len(f.requests()) != 0 {
		t.Errorf("a list moved windows: %v", f.requests())
	}
}

func TestWaylandWithoutWindowList(t *testing.T) {
	startFake(t, &fakeLabwc{noList: true})
	if _, err := wlWindows(nil); err != errNoWindowList {
		t.Fatalf("got %v", err)
	}
	r := windowsHost(request{Cmd: "windows.list"})
	if r["ok"] != false || r["none"] != true {
		t.Fatalf("got %v", r)
	}
}

func TestBarListsAllButOrOS(t *testing.T) {
	startFake(t, &fakeLabwc{wins: testWins})
	r := windowsHost(request{Cmd: "windows.list", Page: "Notes · orOS"})
	if r["ok"] != true {
		t.Fatal(r)
	}
	got := r["windows"].([]winEntry)
	var kinds []string
	for _, e := range got {
		kinds = append(kinds, e.App+"="+e.Kind)
	}
	want := []string{"Claude=claude", "chromium=web", "org.gimp.GIMP=program"}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("got %v, want %v", kinds, want)
	}
	if !got[0].Min || got[1].Min {
		t.Errorf("minimized flags: %+v", got)
	}
	if r["claude"] != false {
		t.Errorf("a minimized Claude counts as on screen")
	}
}

func TestShowBringsBackMinimized(t *testing.T) {
	f := &fakeLabwc{wins: testWins}
	startFake(t, f)
	if r := windowsHost(request{Cmd: "windows.show", App: "Claude", Title: "Claude"}); r["ok"] != true {
		t.Fatal(r)
	}
	if got, want := f.requests(), []string{"Claude 3", "Claude 4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v (unminimize, activate)", got, want)
	}
	if len(f.seatArg) != 1 || f.seatArg[0] == 0 {
		t.Errorf("activate without the seat: %v", f.seatArg)
	}
}

func TestShowFollowsTheBrowsersTitle(t *testing.T) {
	f := &fakeLabwc{wins: testWins}
	startFake(t, f)
	// The Internet window went to another page since the list.
	if r := windowsHost(request{Cmd: "windows.show", App: "chromium", Title: "old page"}); r["ok"] != true {
		t.Fatal(r)
	}
	if got, want := f.requests(), []string{"chromium 4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestShowNeverPicksOrOS(t *testing.T) {
	wins := []toplevel{
		{App: "chromium", Title: "Notes · orOS"},
		{App: "chromium", Title: "Example"},
	}
	f := &fakeLabwc{wins: wins}
	startFake(t, f)
	if r := windowsHost(request{Cmd: "windows.hide", App: "chromium", Title: "gone", Page: "Notes · orOS"}); r["ok"] != true {
		t.Fatal(r)
	}
	if got := f.requests(); !reflect.DeepEqual(got, []string{"chromium 2"}) || len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	// Two Internet windows and neither title known: nothing moves.
	f2 := &fakeLabwc{wins: append(wins, toplevel{App: "chromium", Title: "Other"})}
	startFake(t, f2)
	if r := windowsHost(request{Cmd: "windows.show", App: "chromium", Title: "gone", Page: "Notes · orOS"}); r["ok"] != false {
		t.Fatal(r)
	}
	if len(f2.requests()) != 0 {
		t.Fatalf("moved %v", f2.requests())
	}
}

func TestHideMinimizes(t *testing.T) {
	f := &fakeLabwc{wins: testWins}
	startFake(t, f)
	if r := windowsHost(request{Cmd: "windows.hide", App: "org.gimp.GIMP", Title: "GNU Image Manipulation Program"}); r["ok"] != true {
		t.Fatal(r)
	}
	if got := f.requests(); !reflect.DeepEqual(got, []string{"org.gimp.GIMP 2"}) {
		t.Fatalf("got %v", got)
	}
}

func TestFillOnlyWithoutClaudeBeside(t *testing.T) {
	tiled := toplevel{App: "chrome-localhost__-Default", Title: "orOS"}
	cases := []struct {
		name string
		wins []toplevel
		want []string
	}{
		{"Claude beside orOS", []toplevel{tiled, {App: "Claude", Title: "Claude"}}, nil},
		{"Claude minimized", []toplevel{tiled, {App: "Claude", Title: "Claude", Min: true}}, []string{"chrome-localhost__-Default 0"}},
		{"Claude closed", []toplevel{tiled}, []string{"chrome-localhost__-Default 0"}},
		{"orOS already whole", []toplevel{{App: "chrome-localhost__-Default", Title: "orOS", Max: true}}, nil},
	}
	for _, c := range cases {
		f := &fakeLabwc{wins: c.wins}
		startFake(t, f)
		if code := windowsMain([]string{"--fill"}); code != 0 {
			t.Fatalf("%s: exit %d", c.name, code)
		}
		if got := f.requests(); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestOrosWindowIsKnown(t *testing.T) {
	for _, c := range []struct {
		t    toplevel
		page string
		want bool
	}{
		{toplevel{App: "chrome-localhost__-Default"}, "", true},
		{toplevel{App: "Chrome-localhost_47800__-Default", Title: "x"}, "", true},
		{toplevel{App: "chromium", Title: "orOS"}, "", true},
		{toplevel{App: "chromium", Title: "Mail · orOS"}, "", true},
		{toplevel{App: "chromium", Title: "Discreet"}, "Discreet", true},
		{toplevel{App: "chromium", Title: "DuckDuckGo"}, "orOS", false},
		{toplevel{App: "claude", Title: "orOS"}, "orOS", false},
	} {
		if got := isOrosWindow(c.t, c.page); got != c.want {
			t.Errorf("%+v page %q: got %v", c.t, c.page, got)
		}
	}
}

// The shells around Claude and the programs call this program back.
func TestShellsFillOrOS(t *testing.T) {
	for _, s := range []string{claudeShell, softShell} {
		if !strings.Contains(s, `windows --fill`) || !strings.HasSuffix(s, "exit 0") {
			t.Errorf("shell %q does not give orOS the screen back", s)
		}
	}
}

// labwc's rules in the image (later rules win): orOS's window keeps no
// title bar; Claude, the Internet window and every program get labwc's
// (TITLE-1: Proton Mail Bridge opened maximized with no way out).
func TestLabwcTitleBars(t *testing.T) {
	b, err := os.ReadFile("../config/includes.chroot/etc/xdg/oros-labwc/rc.xml")
	if err != nil {
		t.Fatal(err)
	}
	var rc struct {
		Rules []struct {
			ID      string `xml:"identifier,attr"`
			Dec     string `xml:"serverDecoration,attr"`
			Actions []struct {
				Name string `xml:"name,attr"`
				Deco string `xml:"decorations,attr"`
			} `xml:"action"`
		} `xml:"windowRules>windowRule"`
		Layout string `xml:"theme>titlebar>layout"`
	}
	if err := xml.Unmarshal(b, &rc); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rc.Layout, "iconify") {
		t.Errorf("title bar without Minimize: %q", rc.Layout)
	}
	// "none": the server's frame, drawn as nothing (SetDecorations).
	deco := func(app string) string {
		got := ""
		for _, r := range rc.Rules {
			ok, _ := path.Match(strings.ToLower(r.ID), strings.ToLower(app))
			if !ok {
				continue
			}
			if r.Dec != "" {
				got = r.Dec
			}
			for _, a := range r.Actions {
				if a.Name == "SetDecorations" && a.Deco == "none" {
					got = "none"
				}
			}
		}
		return got
	}
	for app, want := range map[string]string{
		"chrome-localhost__-Default": "none", "Claude": "yes", "claude-desktop": "yes",
		"chromium": "yes", "org.gimp.GIMP": "yes", "steam": "yes", "ch.protonmail.protonmail-bridge": "yes",
	} {
		if got := deco(app); got != want {
			t.Errorf("%s: serverDecoration %q, want %q", app, got, want)
		}
	}
}

// QUIET-1: a window that opens by itself after login goes to the bar,
// once per program; orOS, Claude and what was there already stay.
func TestWindowsAtLoginStayBehindOrOS(t *testing.T) {
	oros := toplevel{id: 1, App: "chrome-localhost__-Default", Title: "orOS", Max: true}
	old := toplevel{id: 2, App: "steam", Title: "Steam"}
	before := map[string]bool{oros.App + "\x00" + oros.Title: true, old.App + "\x00" + old.Title: true}
	done := map[string]bool{}
	plan := quietPlan(before, done)
	bridge := toplevel{id: 3, App: "ch.protonmail.protonmail-bridge", Title: "Proton Mail Bridge", Max: true}
	vpn := toplevel{id: 4, App: "chromium", Title: "Welcome - Proton VPN"}
	claude := toplevel{id: 5, App: "Claude", Title: "Claude"}
	got := plan([]toplevel{oros, old, bridge, vpn, claude})
	if len(got) != 2 || got[0] != (wlReq{3, tlSetMinimized}) || got[1] != (wlReq{4, tlSetMinimized}) {
		t.Fatalf("plan: %v", got)
	}
	// brought back by the person: stays
	if got := plan([]toplevel{oros, old, bridge, vpn, claude}); len(got) != 0 {
		t.Fatalf("again: %v", got)
	}
}

// BTN-1 (Chris 2026-12-22: the title bar's buttons on Proton Mail Bridge
// did nothing): a <mouse> section of rc.xml's own replaces all of
// labwc's default mouse bindings, title bar buttons, moving and
// resizing included, unless it starts with <default/>. The real clicks
// are in scripts/test-windows.sh.
func TestLabwcKeepsItsMouseBindings(t *testing.T) {
	b, err := os.ReadFile("../config/includes.chroot/etc/xdg/oros-labwc/rc.xml")
	if err != nil {
		t.Fatal(err)
	}
	var rc struct {
		Mouse struct {
			Inner []byte `xml:",innerxml"`
		} `xml:"mouse"`
	}
	if err := xml.Unmarshal(b, &rc); err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(rc.Mouse.Inner), "")
	d := strings.Index(m, "<default/>")
	if d < 0 {
		t.Fatal("rc.xml's <mouse> has no <default/>: no title bar button would work")
	}
	if c := strings.Index(m, "<context"); c >= 0 && c < d {
		t.Error("<default/> must come before the own bindings, or it replaces them")
	}
	for _, ctx := range []string{"Iconify", "Maximize", "Close", "Titlebar", "Title"} {
		if strings.Contains(m, `<context name="`+ctx+`"`) {
			t.Errorf("rc.xml binds %s itself; keep labwc's default there", ctx)
		}
	}
}
