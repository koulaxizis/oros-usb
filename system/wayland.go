package main

// A small Wayland client for labwc's window list (WIN-1): it speaks the
// wire protocol directly (no cgo, no library) and uses only
// wl_registry, wl_seat and zwlr_foreign_toplevel_manager_v1, the protocol
// taskbars use. Each call connects, reads the open windows, sends what the
// caller asks for (show, minimize, maximize) and leaves.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

// toplevel is one window as labwc reports it.
type toplevel struct {
	id     uint32
	Title  string
	App    string
	Max    bool
	Min    bool
	Active bool
	Full   bool
	closed bool
}

// Requests on zwlr_foreign_toplevel_handle_v1 (version 3).
const (
	tlSetMaximized   = 0
	tlSetMinimized   = 2
	tlUnsetMinimized = 3
	tlActivate       = 4
)

// wlReq is one request on a window; activate takes the seat.
type wlReq struct {
	id uint32
	op uint16
}

const (
	wlDisplayID   = 1
	foreignIface  = "zwlr_foreign_toplevel_manager_v1"
	foreignMaxVer = 3
	wlTimeout     = 3 * time.Second
	wlMaxMessage  = 1 << 16
)

var errNoWindowList = errors.New("this screen has no window list")

// wlSocket is the compositor's socket: WAYLAND_DISPLAY, absolute or in
// XDG_RUNTIME_DIR (the host runs in Chromium, inside labwc).
func wlSocket() (string, error) {
	d := os.Getenv("WAYLAND_DISPLAY")
	if d == "" {
		d = "wayland-0"
	}
	if filepath.IsAbs(d) {
		return d, nil
	}
	rt := os.Getenv("XDG_RUNTIME_DIR")
	if rt == "" {
		return "", errors.New("no XDG_RUNTIME_DIR")
	}
	return filepath.Join(rt, d), nil
}

type wlConn struct {
	c    net.Conn
	next uint32
	// what each of our objects is: "registry", "callback", "seat",
	// "manager" or "toplevel" (the server's ids for the windows).
	kind  map[uint32]string
	wins  map[uint32]*toplevel
	order []uint32
	// globals from the registry: interface -> (name, version)
	globals map[string][2]uint32
	done    map[uint32]bool
}

func (w *wlConn) newID(kind string) uint32 {
	id := w.next
	w.next++
	w.kind[id] = kind
	return id
}

type wlArgs []byte

func (a wlArgs) u32(v uint32) wlArgs { return binary.LittleEndian.AppendUint32(a, v) }
func (a wlArgs) str(s string) wlArgs {
	a = a.u32(uint32(len(s) + 1))
	a = append(a, s...)
	a = append(a, 0)
	for len(a)%4 != 0 {
		a = append(a, 0)
	}
	return a
}

func (w *wlConn) send(obj uint32, op uint16, args wlArgs) error {
	msg := make([]byte, 8, 8+len(args))
	binary.LittleEndian.PutUint32(msg, obj)
	binary.LittleEndian.PutUint32(msg[4:], uint32(8+len(args))<<16|uint32(op))
	msg = append(msg, args...)
	_, err := w.c.Write(msg)
	return err
}

// sync asks the compositor for a callback and reads events until it comes:
// everything asked for before it has then been handled.
func (w *wlConn) sync() error {
	cb := w.newID("callback")
	if err := w.send(wlDisplayID, 0, wlArgs{}.u32(cb)); err != nil {
		return err
	}
	for !w.done[cb] {
		if err := w.read(); err != nil {
			return err
		}
	}
	return nil
}

// wlReader takes arguments out of an event's body.
type wlReader struct {
	b   []byte
	bad bool
}

func (r *wlReader) u32() uint32 {
	if len(r.b) < 4 {
		r.bad = true
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b)
	r.b = r.b[4:]
	return v
}

func (r *wlReader) bytes() []byte {
	n := r.u32()
	p := (n + 3) &^ 3
	if r.bad || uint32(len(r.b)) < p {
		r.bad = true
		return nil
	}
	v := r.b[:n]
	r.b = r.b[p:]
	return v
}

func (r *wlReader) str() string {
	b := r.bytes()
	if len(b) > 0 && b[len(b)-1] == 0 {
		b = b[:len(b)-1]
	}
	return string(b)
}

func (w *wlConn) read() error {
	var h [8]byte
	if _, err := io.ReadFull(w.c, h[:]); err != nil {
		return err
	}
	obj := binary.LittleEndian.Uint32(h[:])
	so := binary.LittleEndian.Uint32(h[4:])
	size, op := so>>16, uint16(so&0xffff)
	if size < 8 || size > wlMaxMessage {
		return fmt.Errorf("wayland: bad message size %d", size)
	}
	body := make([]byte, size-8)
	if _, err := io.ReadFull(w.c, body); err != nil {
		return err
	}
	r := &wlReader{b: body}
	if obj == wlDisplayID {
		if op == 0 { // error(object, code, message)
			r.u32()
			code := r.u32()
			return fmt.Errorf("wayland error %d: %s", code, r.str())
		}
		return nil // delete_id
	}
	switch w.kind[obj] {
	case "registry":
		if op == 0 { // global(name, interface, version)
			name := r.u32()
			iface := r.str()
			ver := r.u32()
			if !r.bad {
				if _, seen := w.globals[iface]; !seen {
					w.globals[iface] = [2]uint32{name, ver}
				}
			}
		}
	case "callback":
		w.done[obj] = true
	case "manager":
		if op == 0 { // toplevel(new_id)
			id := r.u32()
			if !r.bad {
				w.kind[id] = "toplevel"
				w.wins[id] = &toplevel{id: id}
				w.order = append(w.order, id)
			}
		}
	case "toplevel":
		t := w.wins[obj]
		if t == nil {
			return nil
		}
		switch op {
		case 0:
			t.Title = r.str()
		case 1:
			t.App = r.str()
		case 4: // state(array of uint32)
			st := r.bytes()
			t.Max, t.Min, t.Active, t.Full = false, false, false, false
			for i := 0; i+4 <= len(st); i += 4 {
				switch binary.LittleEndian.Uint32(st[i:]) {
				case 0:
					t.Max = true
				case 1:
					t.Min = true
				case 2:
					t.Active = true
				case 3:
					t.Full = true
				}
			}
		case 6:
			t.closed = true
		}
	}
	if r.bad {
		return fmt.Errorf("wayland: short event %d on object %d", op, obj)
	}
	return nil
}

// wlWindows lists the open windows, then sends the requests that plan
// returns for them (nil plan or none: only the list).
func wlWindows(plan func([]toplevel) []wlReq) ([]toplevel, error) {
	sock, err := wlSocket()
	if err != nil {
		return nil, err
	}
	c, err := net.DialTimeout("unix", sock, wlTimeout)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(wlTimeout))
	w := &wlConn{c: c, next: 2, kind: map[uint32]string{}, wins: map[uint32]*toplevel{},
		globals: map[string][2]uint32{}, done: map[uint32]bool{}}
	reg := w.newID("registry")
	if err := w.send(wlDisplayID, 1, wlArgs{}.u32(reg)); err != nil {
		return nil, err
	}
	if err := w.sync(); err != nil {
		return nil, err
	}
	mg, ok := w.globals[foreignIface]
	if !ok {
		return nil, errNoWindowList
	}
	bind := func(iface string, g [2]uint32, max uint32, kind string) (uint32, error) {
		ver := g[1]
		if ver > max {
			ver = max
		}
		id := w.newID(kind)
		return id, w.send(reg, 0, wlArgs{}.u32(g[0]).str(iface).u32(ver).u32(id))
	}
	var seat uint32
	if g, ok := w.globals["wl_seat"]; ok {
		if seat, err = bind("wl_seat", g, 1, "seat"); err != nil {
			return nil, err
		}
	}
	if _, err := bind(foreignIface, mg, foreignMaxVer, "manager"); err != nil {
		return nil, err
	}
	// labwc sends every window with its title, app id and state when the
	// manager is bound, so one round trip has them all.
	if err := w.sync(); err != nil {
		return nil, err
	}
	var list []toplevel
	for _, id := range w.order {
		if t := w.wins[id]; !t.closed {
			list = append(list, *t)
		}
	}
	if plan == nil {
		return list, nil
	}
	reqs := plan(list)
	for _, q := range reqs {
		if w.kind[q.id] != "toplevel" {
			continue
		}
		args := wlArgs{}
		if q.op == tlActivate {
			if seat == 0 {
				continue
			}
			args = args.u32(seat)
		}
		if err := w.send(q.id, q.op, args); err != nil {
			return list, err
		}
	}
	if len(reqs) > 0 {
		if err := w.sync(); err != nil {
			return list, err
		}
	}
	return list, nil
}
