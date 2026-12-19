package main

// Files over Bluetooth (BT-FILES, Chris 2026-12-19, card «Ναι, πρόσθεσέ
// την»). obexd (package bluez-obexd, a user service started on demand on
// the session bus as org.bluez.obex) does the sending and receiving.
//
// Sending: orOS Files › This computer › "Send to a phone" (oros
// files/computer.js) asks the orOS launcher (oros-portable
// computerfs.go, op btsend), which runs "oros-system bt send --mac M
// --path P". That starts a helper of its own ("bt-send") so the send
// goes on after the call; it writes its progress into a small file in RAM
// that "oros-system bt sends" lists. Only regular files go, only to paired
// devices.
//
// Receiving: oros-system idle registers an obexd agent for the whole
// session. A file a paired device pushes waits for the person: the
// extension's ping hands the question to the orOS page (btFile), which
// shows the sender, the name and the size with Accept and Decline
// (obex.answer). Accepted files go to Downloads under a name not taken
// yet, and a notice says so in orOS's notification centre. No answer in
// time, or a device that is not paired, is a no.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	obexName         = "org.bluez.obex"
	obexPath         = dbus.ObjectPath("/org/bluez/obex")
	obexAgentPath    = dbus.ObjectPath("/org/oros/obexagent")
	obexAnswerWithin = 50 * time.Second
	obexSendKeep     = 10 * time.Minute
)

var (
	// obexBus is the bus obexd is on (a test's own bus in tests).
	obexBus = dbus.ConnectSessionBus
	// obexBluez answers whether a device is paired and its name (BlueZ
	// on the system bus; a test sets its own).
	obexBluez = bluezDevice
)

func bluezDevice(mac string) (name string, paired bool) {
	conn, err := btBus()
	if err != nil {
		return "", false
	}
	defer conn.Close()
	dev := conn.Object(bluezName, btAdapterPath+dbus.ObjectPath("/dev_"+strings.ReplaceAll(mac, ":", "_")))
	if v, err := dev.GetProperty("org.bluez.Device1.Paired"); err == nil {
		paired, _ = v.Value().(bool)
	}
	if v, err := dev.GetProperty("org.bluez.Device1.Alias"); err == nil {
		name, _ = v.Value().(string)
	}
	return cut(name, 80), paired
}

// ---------- sending ----------

// btSend is one file on its way, as "bt sends" lists it.
type btSend struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Device string `json:"device"`
	Size   int64  `json:"size"`
	Sent   int64  `json:"sent"`
	// Status: "waiting" (the phone has not said yes yet), "sending",
	// "done" or "failed".
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	At     int64  `json:"at"`
}

func btSendFile(id string) string { return btFile("send-" + id) }

func writeSend(s btSend) {
	s.At = time.Now().Unix()
	b, _ := json.Marshal(s)
	tmp := btSendFile(s.ID) + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, btSendFile(s.ID))
	}
}

// btSends lists the sends of the last minutes, newest first; finished ones
// older than obexSendKeep are removed.
func btSends() []btSend {
	m, _ := filepath.Glob(btFile("send-*"))
	list := []btSend{}
	for _, f := range m {
		if strings.HasSuffix(f, ".tmp") {
			continue
		}
		var s btSend
		b, err := os.ReadFile(f)
		if err != nil || json.Unmarshal(b, &s) != nil {
			continue
		}
		if (s.Status == "done" || s.Status == "failed") && time.Since(time.Unix(s.At, 0)) > obexSendKeep {
			_ = os.Remove(f)
			continue
		}
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID > list[j].ID })
	return list
}

// sendable checks what may go: a regular file, to a paired device.
func sendable(mac, path string) (name string, size int64, err error) {
	if !macRe.MatchString(mac) {
		return "", 0, errors.New("no device")
	}
	if !filepath.IsAbs(path) {
		return "", 0, errors.New("no file")
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return "", 0, errors.New("only files can be sent")
	}
	name, paired := obexBluez(mac)
	if !paired {
		return "", 0, errors.New("the device is not paired")
	}
	if name == "" {
		name = mac
	}
	return name, st.Size(), nil
}

// btOutDir is where the orOS launcher keeps a file of the orOS disk until
// its send ends (oros-portable btfiles.go); only files there are removed.
func btOutDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "oros-bt-out")
}

// removeSent removes a handed-over file and its own folder, only inside
// btOutDir.
func removeSent(path string) {
	base := btOutDir()
	dir := filepath.Dir(filepath.Clean(path))
	if base == "" || filepath.Dir(dir) != base {
		return
	}
	_ = os.RemoveAll(dir)
}

// btSendStart checks the send and starts its helper; remove: the file is
// a copy for this send only (removeSent when it ends).
func btSendStart(mac, path string, remove bool) (string, error) {
	path = filepath.Clean(path)
	device, size, err := sendable(mac, path)
	if err != nil {
		return "", err
	}
	id := strconv.FormatInt(time.Now().UnixNano(), 36)
	writeSend(btSend{ID: id, Name: filepath.Base(path), Device: device, Size: size, Status: "waiting"})
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	args := []string{"bt-send", id, mac, path}
	if remove {
		args = append(args, "remove")
	}
	cmd := exec.Command(self, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		writeSend(btSend{ID: id, Name: filepath.Base(path), Device: device, Size: size, Status: "failed", Error: err.Error()})
		return "", err
	}
	_ = cmd.Process.Release()
	return id, nil
}

// btSendRun is the helper: one file, one session, then it ends.
func btSendRun(id, mac, path string, remove bool) int {
	if remove {
		defer removeSent(path)
	}
	s := btSend{ID: id, Name: filepath.Base(path), Status: "waiting"}
	failed := func(err error) int {
		s.Status, s.Error = "failed", cut(err.Error(), 200)
		writeSend(s)
		return 1
	}
	device, size, err := sendable(mac, path)
	s.Device, s.Size = device, size
	if err != nil {
		return failed(err)
	}
	writeSend(s)
	conn, err := obexBus()
	if err != nil {
		return failed(err)
	}
	defer conn.Close()
	client := conn.Object(obexName, obexPath)
	var session dbus.ObjectPath
	if err := client.Call("org.bluez.obex.Client1.CreateSession", 0, mac,
		map[string]dbus.Variant{"Target": dbus.MakeVariant("opp")}).Store(&session); err != nil {
		return failed(err)
	}
	defer client.Call("org.bluez.obex.Client1.RemoveSession", 0, session)
	var transfer dbus.ObjectPath
	var props map[string]dbus.Variant
	if err := conn.Object(obexName, session).Call("org.bluez.obex.ObjectPush1.SendFile", 0, path).Store(&transfer, &props); err != nil {
		return failed(err)
	}
	tr := conn.Object(obexName, transfer)
	// obexd drops a transfer as soon as it ends: its last word comes as a
	// signal, so a quick send is not taken for a lost one.
	_ = conn.AddMatchSignal(dbus.WithMatchObjectPath(transfer),
		dbus.WithMatchInterface("org.freedesktop.DBus.Properties"), dbus.WithMatchMember("PropertiesChanged"))
	sig := make(chan *dbus.Signal, 32)
	conn.Signal(sig)
	final := ""
	// The phone asks its person first; a transfer that never starts
	// ends after 2 minutes, one that stops moving after 1.
	started, moved, last := time.Now(), time.Now(), int64(-1)
	for {
		time.Sleep(500 * time.Millisecond)
	drain:
		for {
			select {
			case m := <-sig:
				if m.Path != transfer || len(m.Body) < 2 {
					continue
				}
				if ch, ok := m.Body[1].(map[string]dbus.Variant); ok {
					if v, ok := ch["Status"].Value().(string); ok && (v == "complete" || v == "error") {
						final = v
					}
				}
			default:
				break drain
			}
		}
		st := final
		v, err := tr.GetProperty("org.bluez.obex.Transfer1.Status")
		if err != nil && st == "" {
			return failed(errors.New("the phone said no or went away"))
		}
		if st == "" {
			st, _ = v.Value().(string)
		}
		if v, err := tr.GetProperty("org.bluez.obex.Transfer1.Transferred"); err == nil {
			if n, ok := v.Value().(uint64); ok {
				s.Sent = int64(n)
			}
		}
		switch st {
		case "complete":
			s.Status, s.Sent = "done", s.Size
			writeSend(s)
			return 0
		case "error":
			return failed(errors.New("the phone said no or went away"))
		case "active":
			s.Status = "sending"
		}
		if s.Sent != last {
			last, moved = s.Sent, time.Now()
		}
		writeSend(s)
		if s.Status == "waiting" && time.Since(started) > 2*time.Minute ||
			s.Status == "sending" && time.Since(moved) > time.Minute {
			_ = tr.Call("org.bluez.obex.Transfer1.Cancel", 0).Err
			return failed(errors.New("no answer from the phone"))
		}
	}
}

// btMain is "oros-system bt devices|send|sends" for the orOS launcher.
func btMain(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: oros-system bt devices | send --mac M --path P | sends")
		return 2
	}
	out := func(v any) int {
		b, _ := json.Marshal(v)
		fmt.Println(string(b))
		return 0
	}
	switch args[0] {
	case "devices":
		r := btList()
		if r["ok"] != true {
			return out([]btDevice{})
		}
		return out(r["devices"])
	case "sends":
		return out(btSends())
	case "send":
		fs := flag.NewFlagSet("bt send", flag.ContinueOnError)
		mac := fs.String("mac", "", "")
		path := fs.String("path", "", "")
		remove := fs.Bool("remove", false, "")
		if fs.Parse(args[1:]) != nil {
			return 2
		}
		if *remove && filepath.Dir(filepath.Dir(filepath.Clean(*path))) != btOutDir() {
			fmt.Fprintln(os.Stderr, "Error: no file")
			return 1
		}
		id, err := btSendStart(*mac, *path, *remove)
		if err != nil {
			if *remove {
				removeSent(*path)
			}
			fmt.Fprintln(os.Stderr, "Error: "+err.Error())
			return 1
		}
		return out(map[string]string{"id": id})
	}
	return 2
}

// ---------- receiving ----------

// obexAsk is a file that waits for the person.
type obexAsk struct {
	ID     string `json:"id"`
	Device string `json:"device"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
}

type obexAgent struct {
	conn *dbus.Conn
	mu   sync.Mutex
	seq  int
	home string
}

var errObexRejected = dbus.NewError("org.bluez.obex.Error.Rejected", []interface{}{"not allowed"})

// safeName keeps a pushed file's name to one plain name.
func safeName(n string) string {
	n = filepath.Base(strings.ReplaceAll(n, "\\", "/"))
	n = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, n)
	n = strings.TrimLeft(strings.TrimSpace(n), ".")
	if r := []rune(n); len(r) > 120 {
		ext := filepath.Ext(n)
		if len([]rune(ext)) > 10 {
			ext = ""
		}
		n = string(r[:120-len([]rune(ext))]) + ext
	}
	if n == "" || n == "/" {
		n = "file"
	}
	return n
}

// freePath is dir/name, or "name (2).ext" and so on when it is taken.
func freePath(dir, name string) string {
	p := filepath.Join(dir, name)
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 1000; i++ {
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
	}
	return filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, time.Now().UnixNano(), ext))
}

func (a *obexAgent) Release() *dbus.Error { return nil }
func (a *obexAgent) Cancel() *dbus.Error  { _ = os.Remove(btFile("obex-ask")); return nil }

// AuthorizePush answers with where the file goes, after the person's yes.
func (a *obexAgent) AuthorizePush(transfer dbus.ObjectPath) (string, *dbus.Error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	tr := a.conn.Object(obexName, transfer)
	ask := obexAsk{}
	if v, err := tr.GetProperty("org.bluez.obex.Transfer1.Name"); err == nil {
		ask.Name, _ = v.Value().(string)
	}
	if v, err := tr.GetProperty("org.bluez.obex.Transfer1.Size"); err == nil {
		if n, ok := v.Value().(uint64); ok {
			ask.Size = int64(n)
		}
	}
	var mac string
	if v, err := tr.GetProperty("org.bluez.obex.Transfer1.Session"); err == nil {
		if sp, ok := v.Value().(dbus.ObjectPath); ok {
			if d, err := a.conn.Object(obexName, sp).GetProperty("org.bluez.obex.Session1.Destination"); err == nil {
				mac, _ = d.Value().(string)
			}
		}
	}
	if !macRe.MatchString(mac) {
		return "", errObexRejected
	}
	device, paired := obexBluez(mac)
	if !paired {
		logf("obex: a file from %s refused: not paired", mac)
		return "", errObexRejected
	}
	ask.Device = device
	ask.Name = safeName(ask.Name)
	a.seq++
	ask.ID = strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.Itoa(a.seq)
	b, _ := json.Marshal(ask)
	_ = os.Remove(btFile("obex-answer"))
	if os.WriteFile(btFile("obex-ask"), b, 0o600) != nil {
		return "", errObexRejected
	}
	defer os.Remove(btFile("obex-ask"))
	for end := time.Now().Add(obexAnswerWithin); time.Now().Before(end); time.Sleep(300 * time.Millisecond) {
		ans, err := os.ReadFile(btFile("obex-answer"))
		if err != nil {
			continue
		}
		f := strings.Fields(string(ans))
		if len(f) != 2 || f[0] != ask.ID {
			continue
		}
		_ = os.Remove(btFile("obex-answer"))
		if f[1] != "yes" {
			return "", errObexRejected
		}
		dir := filepath.Join(filesHome(a.home), "Downloads")
		if os.MkdirAll(dir, 0o755) != nil {
			return "", errObexRejected
		}
		dest := freePath(dir, ask.Name)
		go a.watch(tr, dest, ask)
		return dest, nil
	}
	return "", errObexRejected
}

// watch tells orOS when an accepted file has arrived.
func (a *obexAgent) watch(tr dbus.BusObject, dest string, ask obexAsk) {
	for i := 0; i < 24*3600; i++ {
		time.Sleep(time.Second)
		v, err := tr.GetProperty("org.bluez.obex.Transfer1.Status")
		st, _ := v.Value().(string)
		if err != nil || st == "complete" || st == "error" {
			if _, serr := os.Stat(dest); st == "complete" || (err != nil && serr == nil) {
				addNotice(notice{Key: "bt-" + ask.ID, Slot: "bt-" + ask.ID, App: "Bluetooth",
					Summary: filepath.Base(dest), Body: ask.Device + " › Downloads"})
			}
			return
		}
	}
}

// obexAskNow is the file waiting for an answer, for the ping.
func obexAskNow() *obexAsk {
	b, err := os.ReadFile(btFile("obex-ask"))
	if err != nil {
		return nil
	}
	var a obexAsk
	if json.Unmarshal(b, &a) != nil || a.ID == "" {
		return nil
	}
	return &a
}

func obexAnswer(id string, yes bool) reply {
	if id == "" || strings.ContainsAny(id, "/\n ") {
		return reply{"ok": false, "error": "no file"}
	}
	v := "no"
	if yes {
		v = "yes"
	}
	if err := os.WriteFile(btFile("obex-answer"), []byte(id+" "+v), 0o600); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true}
}

// serveObex registers the agent with obexd for as long as oros-system
// idle runs (starting obexd too); nothing happens without obexd.
func serveObex() {
	conn, err := obexBus()
	if err != nil {
		logf("obex: no session bus: %v", err)
		return
	}
	home, _ := os.UserHomeDir()
	a := &obexAgent{conn: conn, home: home}
	if err := conn.Export(a, obexAgentPath, "org.bluez.obex.Agent1"); err != nil {
		logf("obex: export: %v", err)
		return
	}
	go func() {
		// obexd may come late (or after a Bluetooth restart): try for a while.
		for i := 0; i < 20; i++ {
			c := conn.Object(obexName, obexPath).Call("org.bluez.obex.AgentManager1.RegisterAgent", 0, obexAgentPath)
			if c.Err == nil {
				return
			}
			if i == 0 {
				logf("obex: register agent: %v", c.Err)
			}
			time.Sleep(15 * time.Second)
		}
	}()
}
