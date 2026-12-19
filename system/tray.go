package main

// Tray icons of the programs on orOS (Chris 2026-12-19, card «Μέσα στο
// orOS»). Proton Mail Bridge, Steam and others put an icon in the
// computer's tray (StatusNotifierItem); the session had no tray, so they
// had none (live test: "org.kde.StatusNotifierWatcher was not provided").
//
// oros-system idle is the watcher (org.kde.StatusNotifierWatcher) for as
// long as the session runs. Every 3 s it reads each registered item (its
// title, status and icon) and writes them to a small file in RAM; the
// System extension's windows.list (polled every 3 s for the window
// buttons) carries that list, and orOS's top bar shows the icons next to
// the window buttons. The commands act only on items in that list:
//
//   - "tray.activate" {id}: the item's Activate (a click); an item that
//     is only a menu answers {menu: true}.
//   - "tray.menu" {id}: the item's menu (com.canonical.dbusmenu), as text.
//   - "tray.event" {id, value}: a click on menu entry value.
//
// Icons travel only as PNG or SVG data URLs (the page shows them in <img>,
// where an SVG runs no script); labels only as text.

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	sniWatcherName  = "org.kde.StatusNotifierWatcher"
	sniWatcherPath  = "/StatusNotifierWatcher"
	sniItemIface    = "org.kde.StatusNotifierItem"
	dbusMenuIface   = "com.canonical.dbusmenu"
	trayIconMaxSize = 96 * 1024
)

// trayItem is one icon as the extension gets it.
type trayItem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Icon   string `json:"icon,omitempty"`
	Status string `json:"status,omitempty"`
	Menu   bool   `json:"menu,omitempty"`
	// where it lives on the bus (not for the page, kept in the file)
	Bus      string `json:"bus"`
	Path     string `json:"path"`
	MenuPath string `json:"menuPath,omitempty"`
}

type traySnap struct {
	Rev   string     `json:"rev"`
	Items []trayItem `json:"items"`
}

func trayFile() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "oros-tray-"+strconv.Itoa(os.Getuid())+".json")
}

func readTray() traySnap {
	var s traySnap
	if b, err := os.ReadFile(trayFile()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

// trayForPage is the list without the bus addresses.
func trayForPage() (string, []map[string]any) {
	s := readTray()
	out := []map[string]any{}
	for _, it := range s.Items {
		if it.Status == "Passive" {
			continue
		}
		m := map[string]any{"id": it.ID, "title": it.Title}
		if it.Icon != "" {
			m["icon"] = it.Icon
		}
		if it.Status == "NeedsAttention" {
			m["attention"] = true
		}
		out = append(out, m)
	}
	return s.Rev, out
}

// ---------- the watcher (oros-system idle) ----------

type sniWatcher struct {
	conn  *dbus.Conn
	mu    sync.Mutex
	items map[string][2]string // id -> bus name, object path
	props *prop.Properties
}

func (w *sniWatcher) RegisterStatusNotifierItem(service string, sender dbus.Sender) *dbus.Error {
	bus, path := string(sender), "/StatusNotifierItem"
	if strings.HasPrefix(service, "/") {
		path = service
	} else if service != "" {
		bus = service
	}
	if !dbus.ObjectPath(path).IsValid() {
		return dbus.MakeFailedError(errors.New("bad path"))
	}
	id := bus + path
	w.mu.Lock()
	_, had := w.items[id]
	w.items[id] = [2]string{bus, path}
	list := w.listLocked()
	w.mu.Unlock()
	w.props.SetMust(sniWatcherName, "RegisteredStatusNotifierItems", list)
	if !had {
		_ = w.conn.Emit(sniWatcherPath, sniWatcherName+".StatusNotifierItemRegistered", id)
	}
	return nil
}

func (w *sniWatcher) RegisterStatusNotifierHost(string) *dbus.Error { return nil }

func (w *sniWatcher) listLocked() []string {
	l := []string{}
	for id := range w.items {
		l = append(l, id)
	}
	sort.Strings(l)
	return l
}

// gone forgets the items of a bus name that left.
func (w *sniWatcher) gone(name string) {
	w.mu.Lock()
	var left []string
	for id, a := range w.items {
		if a[0] == name {
			delete(w.items, id)
			left = append(left, id)
		}
	}
	list := w.listLocked()
	w.mu.Unlock()
	if len(left) == 0 {
		return
	}
	w.props.SetMust(sniWatcherName, "RegisteredStatusNotifierItems", list)
	for _, id := range left {
		_ = w.conn.Emit(sniWatcherPath, sniWatcherName+".StatusNotifierItemUnregistered", id)
	}
}

// serveTray owns org.kde.StatusNotifierWatcher and keeps the tray file up
// to date for as long as oros-system idle runs.
func serveTray() {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logf("tray: no session bus: %v", err)
		return
	}
	w := &sniWatcher{conn: conn, items: map[string][2]string{}}
	if err := conn.Export(w, sniWatcherPath, sniWatcherName); err != nil {
		logf("tray: export: %v", err)
		conn.Close()
		return
	}
	props, err := prop.Export(conn, sniWatcherPath, prop.Map{sniWatcherName: {
		"RegisteredStatusNotifierItems":  {Value: []string{}, Emit: prop.EmitTrue},
		"IsStatusNotifierHostRegistered": {Value: true, Emit: prop.EmitFalse},
		"ProtocolVersion":                {Value: int32(0), Emit: prop.EmitFalse},
	}})
	if err != nil {
		logf("tray: properties: %v", err)
		conn.Close()
		return
	}
	w.props = props
	r, err := conn.RequestName(sniWatcherName, dbus.NameFlagDoNotQueue)
	if err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		logf("tray: name not ours (%v, %v)", r, err)
		conn.Close()
		return
	}
	// a program that left takes its icon with it
	if err := conn.AddMatchSignal(dbus.WithMatchInterface("org.freedesktop.DBus"), dbus.WithMatchMember("NameOwnerChanged")); err == nil {
		ch := make(chan *dbus.Signal, 16)
		conn.Signal(ch)
		go func() {
			for sig := range ch {
				if sig.Name != "org.freedesktop.DBus.NameOwnerChanged" || len(sig.Body) != 3 {
					continue
				}
				name, _ := sig.Body[0].(string)
				if owner, _ := sig.Body[2].(string); owner == "" {
					w.gone(name)
				}
			}
		}()
	}
	_ = os.Remove(trayFile())
	go func() {
		for {
			w.mu.Lock()
			ids := w.listLocked()
			addrs := map[string][2]string{}
			for _, id := range ids {
				addrs[id] = w.items[id]
			}
			w.mu.Unlock()
			writeTray(readItems(conn, ids, addrs))
			time.Sleep(3 * time.Second)
		}
	}()
}

func readItems(conn *dbus.Conn, ids []string, addrs map[string][2]string) []trayItem {
	var out []trayItem
	for _, id := range ids {
		a := addrs[id]
		var p map[string]dbus.Variant
		obj := conn.Object(a[0], dbus.ObjectPath(a[1]))
		if err := obj.Call("org.freedesktop.DBus.Properties.GetAll", 0, sniItemIface).Store(&p); err != nil {
			continue
		}
		out = append(out, itemFromProps(id, a[0], a[1], p))
	}
	return out
}

func vstr(p map[string]dbus.Variant, k string) string {
	if v, ok := p[k]; ok {
		s, _ := v.Value().(string)
		return s
	}
	return ""
}

// itemFromProps turns an item's properties into what the page shows.
func itemFromProps(id, bus, path string, p map[string]dbus.Variant) trayItem {
	it := trayItem{ID: trayID(id), Bus: bus, Path: path, Status: vstr(p, "Status")}
	it.Title = cut(vstr(p, "Title"), 80)
	if t, ok := p["ToolTip"]; ok {
		// (sa(iiay)ss): icon name, pixmaps, title, text
		if s, ok := t.Value().([]any); ok && len(s) == 4 {
			if title, _ := s[2].(string); title != "" {
				it.Title = cut(title, 80)
			}
		}
	}
	if it.Title == "" {
		it.Title = cut(vstr(p, "Id"), 80)
	}
	if m, ok := p["Menu"]; ok {
		if mp, _ := m.Value().(dbus.ObjectPath); mp.IsValid() && mp != "/" {
			it.MenuPath = string(mp)
		}
	}
	if v, ok := p["ItemIsMenu"]; ok {
		it.Menu, _ = v.Value().(bool)
	}
	name, pix := "IconName", "IconPixmap"
	if it.Status == "NeedsAttention" {
		if vstr(p, "AttentionIconName") != "" || p["AttentionIconPixmap"].Value() != nil {
			name, pix = "AttentionIconName", "AttentionIconPixmap"
		}
	}
	if v, ok := p[pix]; ok {
		it.Icon = pixmapIcon(v)
	}
	if it.Icon == "" {
		it.Icon = themeIcon(vstr(p, name), vstr(p, "IconThemePath"))
	}
	return it
}

// trayID names an item for the page without its bus address.
func trayID(id string) string {
	h := sha256.Sum256([]byte(id))
	return hex.EncodeToString(h[:8])
}

// pixmapIcon picks the pixmap closest to 32 px (ARGB32, big-endian) and
// makes it a PNG data URL.
func pixmapIcon(v dbus.Variant) string {
	var list [][]any
	switch x := v.Value().(type) {
	case [][]any:
		list = x
	default:
		var pm []struct {
			W, H int32
			Data []byte
		}
		if dbus.Store([]any{v.Value()}, &pm) != nil {
			return ""
		}
		for _, p := range pm {
			list = append(list, []any{p.W, p.H, p.Data})
		}
	}
	best, bestD := -1, 1<<30
	for i, p := range list {
		if len(p) != 3 {
			continue
		}
		w, _ := p[0].(int32)
		h, _ := p[1].(int32)
		d, _ := p[2].([]byte)
		if w <= 0 || h <= 0 || w > 512 || h > 512 || len(d) != int(w)*int(h)*4 {
			continue
		}
		dist := int(w) - 32
		if dist < 0 {
			dist = -dist * 2 // smaller ones look worse
		}
		if dist < bestD {
			best, bestD = i, dist
		}
	}
	if best < 0 {
		return ""
	}
	w, _ := list[best][0].(int32)
	h, _ := list[best][1].(int32)
	d, _ := list[best][2].([]byte)
	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	for i := 0; i < int(w)*int(h); i++ {
		img.Set(i%int(w), i/int(w), color.NRGBA{R: d[i*4+1], G: d[i*4+2], B: d[i*4+3], A: d[i*4]})
	}
	var b bytes.Buffer
	if png.Encode(&b, img) != nil || b.Len() > trayIconMaxSize {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// iconDirs are where a named icon is looked for (the item's own theme
// path first, then Flatpak's exports, then the system's).
var iconDirs = func(themePath string) []string {
	home, _ := os.UserHomeDir()
	var roots []string
	if themePath != "" && filepath.IsAbs(themePath) {
		roots = append(roots, themePath)
	}
	roots = append(roots,
		filepath.Join(home, ".local/share/flatpak/exports/share/icons"),
		"/var/lib/flatpak/exports/share/icons",
		filepath.Join(home, ".local/share/icons"),
		"/usr/share/icons")
	var dirs []string
	for _, r := range roots {
		dirs = append(dirs, r)
		for _, s := range []string{"32x32", "48x48", "24x24", "64x64", "22x22", "128x128", "256x256", "scalable"} {
			for _, theme := range []string{"hicolor", "Adwaita"} {
				for _, cat := range []string{"apps", "status"} {
					dirs = append(dirs, filepath.Join(r, theme, s, cat))
				}
			}
		}
	}
	return append(dirs, "/usr/share/pixmaps")
}

func themeIcon(name, themePath string) string {
	if name == "" || strings.ContainsAny(name, "/\\") || strings.HasPrefix(name, ".") {
		if filepath.IsAbs(name) {
			return iconFile(name)
		}
		return ""
	}
	for _, d := range iconDirs(themePath) {
		for _, ext := range []string{".png", ".svg"} {
			if s := iconFile(filepath.Join(d, name+ext)); s != "" {
				return s
			}
		}
	}
	return ""
}

func iconFile(p string) string {
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > trayIconMaxSize {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
	case strings.EqualFold(filepath.Ext(p), ".svg") && bytes.Contains(b[:min(len(b), 1024)], []byte("<svg")):
		return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b)
	}
	return ""
}

func writeTray(items []trayItem) {
	b, _ := json.Marshal(items)
	h := sha256.Sum256(b)
	s := traySnap{Rev: hex.EncodeToString(h[:8]), Items: items}
	if s.Rev == readTray().Rev {
		return
	}
	out, _ := json.Marshal(s)
	tmp := trayFile() + ".new"
	if os.WriteFile(tmp, out, 0o600) == nil {
		_ = os.Rename(tmp, trayFile())
	}
}

// ---------- the commands (native host) ----------

func trayFind(id string) (trayItem, bool) {
	for _, it := range readTray().Items {
		if it.ID == id {
			return it, true
		}
	}
	return trayItem{}, false
}

func trayCmd(req request) reply {
	it, ok := trayFind(req.ID)
	if !ok {
		return reply{"ok": false, "error": "no such icon"}
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fail(err, "")
	}
	defer conn.Close()
	switch req.Cmd {
	case "tray.activate":
		if it.Menu && it.MenuPath != "" {
			return reply{"ok": true, "menu": true}
		}
		call := conn.Object(it.Bus, dbus.ObjectPath(it.Path)).Call(sniItemIface+".Activate", 0, int32(0), int32(0))
		if call.Err != nil {
			if it.MenuPath != "" {
				return reply{"ok": true, "menu": true}
			}
			return fail(call.Err, "")
		}
		return reply{"ok": true}
	case "tray.menu":
		if it.MenuPath == "" {
			return reply{"ok": false, "error": "no menu"}
		}
		obj := conn.Object(it.Bus, dbus.ObjectPath(it.MenuPath))
		_ = obj.Call(dbusMenuIface+".AboutToShow", 0, int32(0)).Err
		var rev uint32
		var layout menuNode
		if err := obj.Call(dbusMenuIface+".GetLayout", 0, int32(0), int32(-1), []string{}).Store(&rev, &layout); err != nil {
			return fail(err, "")
		}
		return reply{"ok": true, "items": menuEntries(layout, 0)}
	case "tray.event":
		if it.MenuPath == "" {
			return reply{"ok": false, "error": "no menu"}
		}
		obj := conn.Object(it.Bus, dbus.ObjectPath(it.MenuPath))
		if err := obj.Call(dbusMenuIface+".Event", 0, int32(req.Value), "clicked", dbus.MakeVariant(int32(0)), uint32(time.Now().Unix())).Err; err != nil {
			return fail(err, "")
		}
		return reply{"ok": true}
	}
	return reply{"ok": false, "error": "unknown"}
}

// menuNode is dbusmenu's (ia{sv}av) layout.
type menuNode struct {
	ID       int32
	Props    map[string]dbus.Variant
	Children []dbus.Variant
}

// menuEntries flattens a menu into text entries: id, label (without the
// "_" access keys), enabled, separator, checked, depth.
func menuEntries(n menuNode, depth int) []map[string]any {
	var out []map[string]any
	for _, c := range n.Children {
		var m menuNode
		if dbus.Store([]any{c.Value()}, &m) != nil {
			continue
		}
		if v, ok := m.Props["visible"]; ok {
			if b, _ := v.Value().(bool); !b {
				continue
			}
		}
		e := map[string]any{"id": m.ID, "depth": depth}
		if vstr(m.Props, "type") == "separator" {
			e["separator"] = true
		} else {
			l := vstr(m.Props, "label")
			l = strings.ReplaceAll(strings.ReplaceAll(l, "__", "\x00"), "_", "")
			e["label"] = cut(strings.ReplaceAll(l, "\x00", "_"), 120)
			en := true
			if v, ok := m.Props["enabled"]; ok {
				en, _ = v.Value().(bool)
			}
			e["enabled"] = en
			if vstr(m.Props, "toggle-type") != "" {
				st, _ := m.Props["toggle-state"].Value().(int32)
				e["checked"] = st == 1
			}
		}
		out = append(out, e)
		if len(m.Children) > 0 && depth < 3 {
			out = append(out, menuEntries(m, depth+1)...)
		}
		if len(out) > 100 {
			break
		}
	}
	return out
}
