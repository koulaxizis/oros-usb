package main

// Printers that need a driver, and printers added by their address (K3,
// gap list 5, Chris 2026-12-14). Driverless printers (AirPrint, IPP
// Everywhere, ipp-usb) still appear by themselves; this adds:
//
//   - "printers.find": the printers CUPS can see that have no queue yet
//     (lpinfo -v: USB, the network through DNS-SD and SNMP), each with
//     the driver orOS would use (IPP Everywhere when the printer speaks
//     it, otherwise the best match for its IEEE 1284 device ID from the
//     drivers in the image: Gutenprint, HPLIP's hpcups, brlaser, splix,
//     foo2zjs, escpr, the OpenPrinting PPDs);
//   - "printers.add": a queue for one of them, or for an address the
//     person types ("192.168.1.20", "printer.local", an ipp:// or
//     socket:// address), tried as IPP Everywhere first;
//   - "printers.remove".
//
// The system resets at every start (only the home folder is kept), so
// each added queue is written to ~/oros/data/printers.json and made
// again at the session's start ("oros-system printers --restore", from
// oros-kiosk). The orOS user is in lpadmin, which CUPS lets add queues.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// savedPrinter is one queue added here.
type savedPrinter struct {
	Name  string `json:"name"`
	URI   string `json:"uri"`
	Model string `json:"model"` // lpadmin -m: "everywhere" or a driver name from lpinfo -m
	Info  string `json:"info,omitempty"`
}

func printersFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "oros", "data", "printers.json")
}

func loadSavedPrinters() []savedPrinter {
	var list []savedPrinter
	b, err := os.ReadFile(printersFile())
	if err == nil {
		_ = json.Unmarshal(b, &list)
	}
	return list
}

func storeSavedPrinters(list []savedPrinter) error {
	p := printersFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(list, "", "  ")
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// foundPrinter is a printer CUPS sees without a queue.
type foundPrinter struct {
	URI    string `json:"uri"`
	Info   string `json:"info"`
	Model  string `json:"model"`  // the driver it would get
	Driver string `json:"driver"` // that driver's name, to show
	Kind   string `json:"kind"`   // "usb" or "network"
}

// lpinfoDevice is one line of "lpinfo -l -v".
type lpinfoDevice struct {
	Class, URI, MakeModel, Info, DeviceID string
}

// parseLpinfoDevices reads "lpinfo -l -v" (blocks of "Device: uri = …"
// followed by indented "key = value" lines).
func parseLpinfoDevices(out string) []lpinfoDevice {
	var list []lpinfoDevice
	var cur *lpinfoDevice
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		k, v, ok := strings.Cut(t, " = ")
		if !ok {
			continue
		}
		switch k {
		case "Device: uri":
			list = append(list, lpinfoDevice{URI: v})
			cur = &list[len(list)-1]
		case "class":
			if cur != nil {
				cur.Class = v
			}
		case "make-and-model":
			if cur != nil {
				cur.MakeModel = v
			}
		case "info":
			if cur != nil {
				cur.Info = v
			}
		case "device-id":
			if cur != nil {
				cur.DeviceID = v
			}
		}
	}
	return list
}

// lpinfoDriver is one line of "lpinfo -m": the name lpadmin takes and
// what it drives.
type lpinfoDriver struct{ Name, Desc string }

func parseLpinfoDrivers(out string) []lpinfoDriver {
	var list []lpinfoDriver
	for _, line := range strings.Split(out, "\n") {
		name, desc, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && name != "" {
			list = append(list, lpinfoDriver{name, strings.TrimSpace(desc)})
		}
	}
	return list
}

// driverRank orders the drivers lpinfo matched to a device: the
// printer's own language first, recommended ones before others.
func driverRank(d lpinfoDriver) int {
	s := strings.ToLower(d.Name + " " + d.Desc)
	r := 50
	switch {
	case strings.HasPrefix(d.Name, "everywhere"), strings.Contains(s, "driverless"):
		r = 0
	case strings.Contains(s, "hpcups"), strings.Contains(s, "brlaser"), strings.Contains(s, "splix"), strings.Contains(s, "escpr"):
		r = 10
	case strings.Contains(s, "gutenprint"):
		r = 20
	case strings.Contains(s, "foomatic") || strings.Contains(s, "openprinting"):
		r = 30
	}
	if strings.Contains(s, "recommended") {
		r -= 5
	}
	if strings.Contains(s, "hpijs") { // needs HPLIP's Python plugin, not in the image
		r += 40
	}
	return r
}

// bestDriver is the driver for a device ID, "" when none fits.
func bestDriver(drivers []lpinfoDriver) (lpinfoDriver, bool) {
	if len(drivers) == 0 {
		return lpinfoDriver{}, false
	}
	sort.SliceStable(drivers, func(a, b int) bool { return driverRank(drivers[a]) < driverRank(drivers[b]) })
	return drivers[0], true
}

// ippURI: a printer that speaks IPP (IPP Everywhere needs no driver).
func ippURI(u string) bool {
	return strings.HasPrefix(u, "ipp://") || strings.HasPrefix(u, "ipps://") ||
		(strings.HasPrefix(u, "dnssd://") && strings.Contains(u, "_ipp"))
}

func printersFind() reply {
	out, err := runFor(40*time.Second, "lpinfo", "-l", "-v", "--timeout", "8", "--exclude-schemes", "beh,cups-brf,cups-pdf,lpd,smb")
	if err != nil && strings.TrimSpace(out) == "" {
		return fail(err, out)
	}
	have := map[string]bool{}
	if v, err := runFor(10*time.Second, "lpstat", "-v"); err == nil {
		for _, line := range strings.Split(v, "\n") {
			if i := strings.LastIndex(line, " "); i >= 0 {
				have[strings.TrimSpace(line[i+1:])] = true
			}
		}
	}
	var found []foundPrinter
	for _, d := range parseLpinfoDevices(out) {
		if d.Class != "direct" && d.Class != "network" || have[d.URI] || !strings.Contains(d.URI, "://") ||
			d.MakeModel == "" || strings.EqualFold(d.MakeModel, "Unknown") {
			continue
		}
		f := foundPrinter{URI: d.URI, Info: strings.TrimSpace(firstNonEmpty(d.Info, d.MakeModel)), Kind: "network"}
		if d.Class == "direct" {
			f.Kind = "usb"
		}
		if ippURI(d.URI) {
			f.Model, f.Driver = "everywhere", "IPP Everywhere"
		} else if d.DeviceID != "" {
			m, _ := runFor(30*time.Second, "lpinfo", "--device-id", d.DeviceID, "-m")
			if best, ok := bestDriver(parseLpinfoDrivers(m)); ok {
				f.Model, f.Driver = best.Name, best.Desc
			}
		}
		found = append(found, f)
	}
	return reply{"ok": true, "found": found}
}

var queueNameUnsafe = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// queueName makes a CUPS queue name from what a printer calls itself.
func queueName(info string, taken map[string]bool) string {
	n := strings.Trim(queueNameUnsafe.ReplaceAllString(info, "_"), "_.-")
	if len(n) > 40 {
		n = strings.Trim(n[:40], "_.-")
	}
	if n == "" {
		n = "Printer"
	}
	name := n
	for i := 2; taken[strings.ToLower(name)]; i++ {
		name = fmt.Sprintf("%s_%d", n, i)
	}
	return name
}

// addressURI turns what the person typed into a device address: a host
// or IP address becomes IPP on the usual path; ipp, ipps, socket, http
// and https addresses are taken as they are.
func addressURI(addr string) (string, error) {
	a := strings.TrimSpace(addr)
	if a == "" || strings.ContainsAny(a, " \t\n'\"\\") {
		return "", errors.New("bad address")
	}
	if strings.Contains(a, "://") {
		u, err := url.Parse(a)
		if err != nil || u.Host == "" {
			return "", errors.New("bad address")
		}
		switch u.Scheme {
		case "ipp", "ipps", "socket", "http", "https":
			return u.String(), nil
		}
		return "", errors.New("use an ipp://, ipps:// or socket:// address")
	}
	host := a
	if h, _, err := net.SplitHostPort(a); err == nil {
		host = h
	}
	if net.ParseIP(strings.Trim(host, "[]")) == nil && !regexp.MustCompile(`^[A-Za-z0-9.-]+$`).MatchString(host) {
		return "", errors.New("bad address")
	}
	return "ipp://" + a + "/ipp/print", nil
}

// allowedModel: a model lpadmin may take from the panel (no paths).
var allowedModel = regexp.MustCompile(`^[A-Za-z0-9_.:/+@-]+$`)

// printersAdd adds a queue: uri from printers.find (model given) or an
// address (IPP Everywhere).
func printersAdd(uri, model, info, address string) reply {
	if address != "" {
		u, err := addressURI(address)
		if err != nil {
			return fail(err, "")
		}
		uri, model = u, "everywhere"
		if info == "" {
			info = strings.TrimSpace(address)
		}
	}
	if uri == "" || !strings.Contains(uri, "://") || strings.ContainsAny(uri, " \t\n'\"") {
		return reply{"ok": false, "error": "no printer"}
	}
	if model == "" {
		return reply{"ok": false, "error": "no driver for this printer"}
	}
	if !allowedModel.MatchString(model) || strings.Contains(model, "..") {
		return reply{"ok": false, "error": "bad driver"}
	}
	taken := map[string]bool{}
	dests, _ := runFor(10*time.Second, "lpstat", "-e")
	for _, n := range strings.Split(dests, "\n") {
		taken[strings.ToLower(strings.TrimSpace(n))] = true
	}
	sp := savedPrinter{Name: queueName(firstNonEmpty(info, "Printer"), taken), URI: uri, Model: model, Info: info}
	if out, err := addQueue(sp); err != nil {
		if address != "" && strings.HasPrefix(uri, "ipp://") {
			return reply{"ok": false, "error": "the printer at this address did not answer as an IPP Everywhere printer; if it is on and on this network, look for it under Find printers", "detail": strings.TrimSpace(out)}
		}
		return fail(err, out)
	}
	list := loadSavedPrinters()
	list = append(list, sp)
	if err := storeSavedPrinters(list); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true, "printer": sp.Name}
}

func addQueue(sp savedPrinter) (string, error) {
	args := []string{"-p", sp.Name, "-E", "-v", sp.URI, "-m", sp.Model}
	if sp.Info != "" {
		args = append(args, "-D", sp.Info)
	}
	// IPP Everywhere asks the printer what it can do, which takes a
	// moment on the network.
	return runFor(60*time.Second, "lpadmin", args...)
}

func printersRemove(name string) reply {
	if !printerName.MatchString(name) {
		return reply{"ok": false, "error": "no printer"}
	}
	if out, err := runFor(20*time.Second, "lpadmin", "-x", name); err != nil {
		return fail(err, out)
	}
	list := loadSavedPrinters()
	kept := list[:0]
	for _, p := range list {
		if p.Name != name {
			kept = append(kept, p)
		}
	}
	if err := storeSavedPrinters(kept); err != nil {
		return fail(err, "")
	}
	return reply{"ok": true}
}

// printersRestore makes the saved queues again at the session's start
// (the system forgot them at the restart). A printer that is away now
// is still made (CUPS waits for it), except IPP Everywhere, which needs
// the printer to answer; it is tried at the next start again.
func printersRestore() int {
	if len(loadSavedPrinters()) == 0 {
		return 0
	}
	// CUPS may still be starting with the session.
	for i := 0; i < 30; i++ {
		if out, _ := runFor(5*time.Second, "lpstat", "-r"); strings.Contains(out, "is running") && !strings.Contains(out, "not running") {
			break
		}
		time.Sleep(time.Second)
	}
	have := map[string]bool{}
	dests, _ := runFor(10*time.Second, "lpstat", "-e")
	for _, n := range strings.Split(dests, "\n") {
		have[strings.TrimSpace(n)] = true
	}
	for _, sp := range loadSavedPrinters() {
		if have[sp.Name] || !printerName.MatchString(sp.Name) || !allowedModel.MatchString(sp.Model) {
			continue
		}
		if out, err := addQueue(sp); err != nil {
			fmt.Fprintf(os.Stderr, "printer %s: %v %s\n", sp.Name, err, strings.TrimSpace(out))
		}
	}
	return 0
}

// printerSaved: the queue was added here (it can be removed).
func printerSaved(name string) bool {
	for _, p := range loadSavedPrinters() {
		if p.Name == name {
			return true
		}
	}
	return false
}
