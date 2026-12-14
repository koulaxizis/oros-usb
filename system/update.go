package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// System updates: the monthly orOS USB release carries the system image
// (filesystem.squashfs, vmlinuz, initrd.img) and update.json. "oros-system
// update" downloads them onto the persistence partition, into slot A or B
// (whichever is not running), and writes /oros-system/boot.cfg there. The
// image's GRUB menu (UEFI) loads that file first: the new system starts
// by default, the previous one and the system on the stick stay in the
// menu. The persistence partition only holds /home, so a new system keeps
// every file and setting. With encrypted data the slots go on the orossys
// partition instead (crypt.go), which GRUB can read before the passphrase.

const (
	updateProgressFile = "/run/oros-update.json"
	updateDir          = "oros-system"
	updateURL          = "https://github.com/koulaxizis/oros-usb/releases/latest/download/update.json"
	versionFile        = "/opt/oros/version"
)

// persistenceRoot is where live-boot mounts the persistence partition;
// tests point it at a folder.
var persistenceRoot = "/run/live/persistence"

var updateFiles = []string{"filesystem.squashfs", "vmlinuz", "initrd.img"}

type updateManifest struct {
	Version string       `json:"version"`
	Files   []updateFile `json:"files"`
	// Nvidia is the release's NVIDIA driver pack (nvidia.go), downloaded
	// only where one is installed. Older systems ignore it.
	Nvidia *updateFile `json:"nvidia,omitempty"`
}

type updateFile struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

func (m updateManifest) size() int64 {
	var n int64
	for _, f := range m.Files {
		n += f.Size
	}
	return n
}

func (m updateManifest) check() error {
	if !regexp.MustCompile(`^[0-9A-Za-z.+-]{1,40}$`).MatchString(m.Version) {
		return fmt.Errorf("bad version %q", m.Version)
	}
	have := map[string]bool{}
	for _, f := range m.Files {
		if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(f.SHA256) || f.Size <= 0 {
			return fmt.Errorf("bad entry for %q", f.Name)
		}
		have[f.Name] = true
	}
	for _, n := range updateFiles {
		if !have[n] {
			return fmt.Errorf("update.json lacks %s", n)
		}
	}
	return nil
}

func currentVersion() string {
	b, _ := os.ReadFile(versionFile)
	return strings.TrimSpace(string(b))
}

// errNoRelease means no system update has been published yet.
var errNoRelease = errors.New("no update published yet")

// fetchManifest reads update.json from a URL or a folder.
func fetchManifest(src string) (updateManifest, error) {
	var m updateManifest
	var r io.ReadCloser
	if strings.HasPrefix(src, "https://") {
		c := &http.Client{Timeout: 30 * time.Second}
		res, err := c.Get(src)
		if err != nil {
			return m, err
		}
		if res.StatusCode == 404 {
			res.Body.Close()
			return m, errNoRelease
		}
		if res.StatusCode != 200 {
			res.Body.Close()
			return m, fmt.Errorf("update.json: %s", res.Status)
		}
		r = res.Body
	} else {
		f, err := os.Open(filepath.Join(src, "update.json"))
		if err != nil {
			return m, err
		}
		r = f
	}
	defer r.Close()
	if err := json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&m); err != nil {
		return m, err
	}
	return m, m.check()
}

// openSource opens one file of the release next to update.json.
func openSource(src, name string) (io.ReadCloser, error) {
	if !strings.HasPrefix(src, "https://") {
		return os.Open(filepath.Join(src, name))
	}
	u, err := url.Parse(src)
	if err != nil {
		return nil, err
	}
	u.Path = path.Join(path.Dir(u.Path), name)
	res, err := http.Get(u.String())
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("%s: %s", name, res.Status)
	}
	return res.Body, nil
}

// persistenceTarget is the mounted persistence partition of the running
// system (the stick's "persistence" or the installed disk's "orosdisk").
func persistenceTarget() string {
	dirs, _ := filepath.Glob(filepath.Join(persistenceRoot, "*"))
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(d, "persistence.conf")); err == nil {
			return d
		}
	}
	return ""
}

var mediaPathRe = regexp.MustCompile(`(?:^|\s)live-media-path=/` + updateDir + `/([AB])(?:\s|$)`)

// runningSlot is the slot the running system started from, "" for the
// system on the stick itself.
func runningSlot(cmdline string) string {
	if m := mediaPathRe.FindStringSubmatch(cmdline); m != nil {
		return m[1]
	}
	return ""
}

// bootArgs keeps the running kernel's live options and points the live
// system at a slot on the partition with the given UUID.
func bootArgs(cmdline, uuid, slot string) string {
	var keep []string
	for _, a := range strings.Fields(cmdline) {
		k := strings.SplitN(a, "=", 2)[0]
		switch k {
		case "BOOT_IMAGE", "initrd", "findiso", "live-media", "live-media-path", "live-media-timeout", "toram":
			continue
		}
		// NVIDIA's options came from GRUB's ${oros_gpu} (gpu.cfg); the new
		// entry asks GRUB again, so removing the driver takes effect there too.
		// The same for Studio's low latency (audio.cfg adds its options to
		// ${oros_gpu}, audio.go).
		if strings.Contains(" "+nvidiaArgs+" ", " "+a+" ") || strings.Contains(" "+audioArgs+" ", " "+a+" ") || a == "${oros_gpu}" {
			continue
		}
		keep = append(keep, a)
	}
	keep = append(keep, "${oros_gpu}")
	// toram: the system is copied into memory and the partition released,
	// so live-boot can then mount the same partition for persistence.
	keep = append(keep, "live-media=/dev/disk/by-uuid/"+uuid, "live-media-path=/"+updateDir+"/"+slot, "toram=filesystem.squashfs")
	return strings.Join(keep, " ")
}

// partitionUUID is the file system UUID of the partition mounted at dir.
var partitionUUID = func(dir string) (string, error) {
	src, err := run("findmnt", "-n", "-o", "SOURCE", "--target", dir)
	if err != nil {
		return "", cmdErr("findmnt", src, err)
	}
	uuid, err := run("blkid", "-s", "UUID", "-o", "value", strings.TrimSpace(src))
	uuid = strings.TrimSpace(uuid)
	if err != nil || uuid == "" {
		return "", cmdErr("blkid", uuid, errors.New("no UUID"))
	}
	return uuid, nil
}

type bootEntry struct{ title, slot, args string }

// bootConfig is the GRUB file the image's menu loads from the persistence
// partition ($orosupd is that partition).
func bootConfig(entries []bootEntry) string {
	var b strings.Builder
	b.WriteString("# Written by oros-system update. The orOS USB menu loads this file.\nset default=0\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "menuentry %q {\n\tlinux ($orosupd)/%s/%s/vmlinuz %s\n\tinitrd ($orosupd)/%s/%s/initrd.img\n}\n",
			e.title, updateDir, e.slot, e.args, updateDir, e.slot)
	}
	return b.String()
}

type updateOpts struct {
	source, target, slots, progress, cmdline string
}

func updateMain(args []string) int {
	fl := flag.NewFlagSet("update", flag.ContinueOnError)
	var o updateOpts
	var yes bool
	fl.StringVar(&o.source, "source", updateURL, "update.json URL, or a folder with update.json and the files")
	fl.StringVar(&o.target, "target", "", "mounted persistence partition (default: the running one)")
	fl.StringVar(&o.slots, "slots", "", "mounted partition for the system slots (default: the persistence partition, or orossys when the data is encrypted)")
	fl.StringVar(&o.progress, "progress", updateProgressFile, "progress file (JSON)")
	fl.StringVar(&o.cmdline, "cmdline", "", "kernel options to start the new system with (default: the running ones)")
	fl.BoolVar(&yes, "yes", false, "update without asking")
	auto := fl.Bool("auto", false, "the automatic update (oros-update-auto.timer): only when the owner left it on, the network is not metered and a newer release is out; updateauto.go")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if *auto {
		return autoUpdateMain()
	}
	// Through sudo (the System button) only the official release, the
	// running system's partition and the fixed progress file are used.
	if os.Getenv("SUDO_USER") != "" {
		o = updateOpts{source: updateURL, progress: updateProgressFile}
	}
	if !yes {
		fmt.Fprintln(os.Stderr, "Run again with --yes to download and install the new system.")
		return 2
	}
	report := progressWriter(o.progress)
	v, err := updateVersion(o, func(step string, pct int) { report(progress{Step: step, Percent: pct}) })
	if errors.Is(err, errUpdateBusy) {
		// The other run reports its own progress; this one leaves it alone.
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err != nil {
		report(progress{Step: "error", Done: true, Error: err.Error()})
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	report(progress{Step: "done", Percent: 100, Done: true, Version: v})
	markStaged(v)
	return 0
}

func progressWriter(file string) func(progress) {
	last := progress{Percent: -1}
	return func(p progress) {
		if p.Step == last.Step && p.Percent == last.Percent && !p.Done {
			return
		}
		last = p
		b, _ := json.Marshal(p)
		tmp := file + ".tmp"
		if os.WriteFile(tmp, b, 0o644) == nil {
			_ = os.Rename(tmp, file)
		}
		fmt.Printf("%s %3d%% %s %s\n", time.Now().Format("15:04:05"), p.Percent, p.Step, p.Error)
	}
}

func update(o updateOpts, step func(string, int)) error {
	_, err := updateVersion(o, step)
	return err
}

// updateLockFile keeps the System button's update and the automatic one
// (updateauto.go) from running at the same time.
var updateLockFile = "/run/oros-update.lock"

// errUpdateBusy: another update is downloading right now.
var errUpdateBusy = errors.New("another system update is running")

// updateVersion is update, and says which version it put in place.
func updateVersion(o updateOpts, step func(string, int)) (string, error) {
	if lf, err := os.OpenFile(updateLockFile, os.O_CREATE|os.O_RDWR, 0o600); err == nil {
		defer lf.Close()
		if err := syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			return "", errUpdateBusy
		}
	}
	var version string
	err := doUpdate(o, step, &version)
	return version, err
}

func doUpdate(o updateOpts, step func(string, int), version *string) error {
	if o.target == "" {
		o.target = persistenceTarget()
	}
	if o.target == "" {
		return errors.New("no persistence partition: updates need one to keep the new system")
	}
	cmdline := o.cmdline
	if cmdline == "" {
		b, err := os.ReadFile("/proc/cmdline")
		if err != nil {
			return err
		}
		cmdline = string(b)
	}
	if !strings.Contains(" "+cmdline+" ", " boot=live ") {
		return errors.New("not a live orOS system")
	}
	slots := o.slots
	if slots == "" {
		dir, release, err := slotsDir(o.target)
		if err != nil {
			return err
		}
		defer release()
		slots = dir
	}
	uuid, err := partitionUUID(slots)
	if err != nil {
		return err
	}

	step("check", 0)
	m, err := fetchManifest(o.source)
	if err != nil {
		return err
	}
	base := filepath.Join(slots, updateDir)
	cur := runningSlot(cmdline)
	slot := "A"
	if cur == "A" {
		slot = "B"
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return err
	}
	// The slot being replaced and leftovers of a broken download are freed
	// first; the running slot stays.
	newDir := filepath.Join(base, slot+".new")
	os.RemoveAll(newDir)
	os.RemoveAll(filepath.Join(base, slot))
	var st syscall.Statfs_t
	if err := syscall.Statfs(slots, &st); err != nil {
		return err
	}
	need := m.size()
	if m.Nvidia != nil && readNvidiaState().File != "" {
		need += m.Nvidia.Size
	}
	if free := int64(st.Bavail) * int64(st.Bsize); free < need+256<<20 {
		return fmt.Errorf("not enough space: %d MB free, %d MB needed", free>>20, (need+256<<20)>>20)
	}
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		return err
	}
	var done int64
	total := m.size()
	for _, f := range m.Files {
		if err := fetchFile(o.source, f, newDir, func(n int64) {
			step("download", int((done+n)*95/total))
		}); err != nil {
			os.RemoveAll(newDir)
			return err
		}
		done += f.Size
	}
	// NVIDIA's driver for the new system, where one is installed. A failed
	// download does not stop the update: that system starts with nouveau
	// and System offers the driver again.
	if m.Nvidia != nil && readNvidiaState().File != "" {
		if err := fetchNvidiaPack(o.source, *m.Nvidia); err != nil {
			logf("update: NVIDIA driver: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(newDir, "version"), []byte(m.Version+"\n"), 0o644); err != nil {
		return err
	}
	if err := os.Rename(newDir, filepath.Join(base, slot)); err != nil {
		return err
	}

	step("boot", 97)
	entries := []bootEntry{{"orOS " + m.Version, slot, bootArgs(cmdline, uuid, slot)}}
	if cur != "" {
		if v, err := os.ReadFile(filepath.Join(base, cur, "version")); err == nil {
			entries = append(entries, bootEntry{"orOS " + strings.TrimSpace(string(v)) + " (previous)", cur, bootArgs(cmdline, uuid, cur)})
		}
	}
	cfg := filepath.Join(base, "boot.cfg")
	if err := os.WriteFile(cfg+".tmp", []byte(bootConfig(entries)), 0o644); err != nil {
		return err
	}
	if err := os.Rename(cfg+".tmp", cfg); err != nil {
		return err
	}
	syscall.Sync()
	*version = m.Version
	return nil
}

// fetchFile copies one release file into dir and checks its size and
// SHA-256 before it counts.
func fetchFile(src string, f updateFile, dir string, progress func(int64)) error {
	if filepath.Base(f.Name) != f.Name {
		return fmt.Errorf("bad file name %q", f.Name)
	}
	in, err := openSource(src, f.Name)
	if err != nil {
		return err
	}
	defer in.Close()
	return copyChecked(in, f, dir, progress)
}

// copyChecked writes in to dir/f.Name and fails unless the size and the
// SHA-256 are the expected ones.
func copyChecked(in io.Reader, f updateFile, dir string, progress func(int64)) error {
	out, err := os.Create(filepath.Join(dir, f.Name))
	if err != nil {
		return err
	}
	h := sha256.New()
	var n int64
	buf := make([]byte, 1<<20)
	for {
		k, rerr := in.Read(buf)
		if k > 0 {
			if _, err := out.Write(buf[:k]); err != nil {
				out.Close()
				return err
			}
			h.Write(buf[:k])
			n += int64(k)
			if n > f.Size {
				out.Close()
				return fmt.Errorf("%s: larger than expected", f.Name)
			}
			progress(n)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return fmt.Errorf("%s: %v", f.Name, rerr)
		}
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if n != f.Size || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
		return fmt.Errorf("%s: download damaged (checksum)", f.Name)
	}
	return nil
}

// fetchNvidiaPack puts the new system's driver pack next to the running
// one (the boot menu keeps both systems).
func fetchNvidiaPack(src string, f updateFile) error {
	if !regexp.MustCompile(`^orOS-USB-[0-9A-Za-z.+-]{1,40}-nvidia\.raw$`).MatchString(f.Name) ||
		!regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(f.SHA256) || f.Size <= 0 {
		return fmt.Errorf("bad NVIDIA entry %q", f.Name)
	}
	tmp := filepath.Join(nvidiaDir, ".new")
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := fetchFile(src, f, tmp, func(int64) {}); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(tmp, f.Name), filepath.Join(nvidiaDir, f.Name)); err != nil {
		return err
	}
	s := readNvidiaState()
	prunePacks(s.File, f.Name)
	return nil
}
