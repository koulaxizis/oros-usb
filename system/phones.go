package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Android phones and tablets in the Disks section and in orOS Files'
// "This computer" (K4, gap list 13): a phone plugged in with "File
// transfer" chosen offers an MTP interface. It is found from sysfs alone
// (nothing opens the phone until the person presses Open, because the
// phone then asks "Allow access?"), listed as a volume with the path
// "mtp:<usb port>", and opened by root's "oros-system mount" with jmtpfs
// under /media/oros like any other disk, owned by the orOS user.

// usbSysfs is where the kernel lists USB devices; a variable for tests.
var usbSysfs = "/sys/bus/usb/devices"

const mtpPrefix = "mtp:"

// phone is one MTP device: its sysfs name ("1-2"), the bus and device
// numbers jmtpfs opens, and what it calls itself.
type phone struct {
	Port, Bus, Dev, Maker, Product, Serial string
}

func readSys(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// findPhones lists USB devices with an interface named "MTP" (Android's
// File transfer) or of the still image class with the MTP protocol.
func findPhones() []phone {
	ents, err := os.ReadDir(usbSysfs)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []phone
	for _, e := range ents {
		name := e.Name()
		i := strings.IndexByte(name, ':')
		if i <= 0 {
			continue // a device, not an interface
		}
		dir := filepath.Join(usbSysfs, name)
		mtp := strings.EqualFold(readSys(dir, "interface"), "MTP") ||
			(readSys(dir, "bInterfaceClass") == "06" && readSys(dir, "bInterfaceSubClass") == "01" && readSys(dir, "bInterfaceProtocol") == "01" && strings.Contains(strings.ToUpper(readSys(dir, "interface")), "MTP"))
		port := name[:i]
		if !mtp || seen[port] || !validPort(port) {
			continue
		}
		seen[port] = true
		dev := filepath.Join(usbSysfs, port)
		p := phone{Port: port, Bus: readSys(dev, "busnum"), Dev: readSys(dev, "devnum"),
			Maker: readSys(dev, "manufacturer"), Product: readSys(dev, "product"), Serial: readSys(dev, "serial")}
		if !digits(p.Bus) || !digits(p.Dev) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Port < out[b].Port })
	return out
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// validPort is a sysfs USB device name: "1-2", "3-1.4.2".
func validPort(s string) bool {
	if s == "" || len(s) > 32 {
		return false
	}
	dash := false
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c == '.':
		case c == '-':
			dash = true
		default:
			return false
		}
	}
	return dash
}

// phoneName is the phone's own name, or "Phone".
func phoneName(p phone) string {
	n := strings.TrimSpace(p.Product)
	if n == "" || strings.EqualFold(n, "MTP") {
		n = strings.TrimSpace(p.Maker + " phone")
	}
	return n
}

// phoneDir is where a phone opens: its name and the end of its serial,
// so two phones of one model do not meet.
func phoneDir(p phone) string {
	name := strings.Trim(unsafeName.ReplaceAllString(phoneName(p), "_"), "_.")
	if name == "" {
		name = "Phone"
	}
	if s := unsafeName.ReplaceAllString(p.Serial, ""); len(s) >= 4 {
		name += "_" + s[len(s)-4:]
	}
	return filepath.Join(mediaRoot, name)
}

// phoneVolumes are the phones as Disks rows; Mount is set while jmtpfs
// serves the phone's folder.
func phoneVolumes() []volume {
	var vs []volume
	for _, p := range findPhones() {
		v := volume{Path: mtpPrefix + p.Port, Label: phoneName(p), FSType: "mtp", Model: p.Maker, USB: true, Phone: true}
		if dir := phoneDir(p); isMountpoint(dir) {
			v.Mount = dir
		}
		vs = append(vs, v)
	}
	return vs
}

func phoneByPath(path string) (phone, error) {
	for _, p := range findPhones() {
		if mtpPrefix+p.Port == path {
			return p, nil
		}
	}
	return phone{}, errors.New("the phone is not connected, or File transfer is not chosen on it")
}

// mountPhone runs as root: jmtpfs serves the phone under /media/oros for
// the orOS user (allow_other, its uid and gid), never runs anything from
// it.
func mountPhone(path, uid, gid string) (string, error) {
	p, err := phoneByPath(path)
	if err != nil {
		return "", err
	}
	dir := phoneDir(p)
	if isMountpoint(dir) {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	out, err := run("jmtpfs", "-device="+p.Bus+","+p.Dev,
		"-o", "allow_other,nosuid,nodev,noexec,uid="+uid+",gid="+gid+",umask=022", dir)
	if err != nil {
		_ = os.Remove(dir)
		return "", errors.New(phoneError(out))
	}
	return dir, nil
}

// phoneError says what the person can do when the phone refuses.
func phoneError(out string) string {
	o := strings.ToLower(out)
	if strings.Contains(o, "no mtp devices") || strings.Contains(o, "unable to open") || strings.Contains(o, "locked") || strings.Contains(o, "permission") {
		return "unlock the phone and allow access to its files, then open it again"
	}
	if s := strings.TrimSpace(out); s != "" {
		return s
	}
	return "the phone did not open"
}

// unmountPhone closes a phone's folder and, first, every jmtpfs folder
// whose phone has gone (unplugged while open: reading those would hang).
// A phone that is not connected any more only gets that clean-up.
func unmountPhone(path string) error {
	for _, dir := range stalePhoneMounts() {
		_, _ = run("umount", "-l", dir)
		_ = os.Remove(dir)
	}
	p, err := phoneByPath(path)
	if err != nil {
		return nil
	}
	dir := phoneDir(p)
	if !isMountpoint(dir) {
		return nil
	}
	if out, err := run("umount", dir); err != nil {
		return cmdErr("umount", out, err)
	}
	_ = os.Remove(dir)
	return nil
}

// stalePhoneMounts are the jmtpfs folders under /media/oros whose phone is
// not connected any more.
func stalePhoneMounts() []string {
	live := map[string]bool{}
	for _, p := range findPhones() {
		live[phoneDir(p)] = true
	}
	var out []string
	b, _ := os.ReadFile(procMounts)
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) > 2 && f[2] == "fuse.jmtpfs" && strings.HasPrefix(f[1], mediaRoot+"/") && !live[f[1]] {
			out = append(out, f[1])
		}
	}
	return out
}

// procMounts is read for open folders; a variable for tests.
var procMounts = "/proc/mounts"
