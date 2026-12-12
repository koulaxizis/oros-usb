package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNvidiaPinSupports(t *testing.T) {
	p := nvidiaPin{DevIDs: []string{"0x1C8D", "0x1340"}}
	if !p.supports(gpuCard{Vendor: "nvidia", DeviceID: "0x1c8d"}) {
		t.Fatal("GTX 1050 Mobile not supported")
	}
	if p.supports(gpuCard{Vendor: "nvidia", DeviceID: "0x1292"}) {
		t.Fatal("a Kepler card (470 branch) taken")
	}
	if p.supports(gpuCard{Vendor: "amd", DeviceID: "0x1c8d"}) {
		t.Fatal("another vendor's id taken")
	}
	cards := []gpuCard{{Vendor: "intel", DeviceID: "0x1616", Boot: true}, {Slot: "0000:01:00.0", Vendor: "nvidia", DeviceID: "0x1340"}}
	if c := nvidiaCardFor(p, cards); c == nil || c.Slot != "0000:01:00.0" {
		t.Fatalf("card %+v", c)
	}
}

func TestParseMokTest(t *testing.T) {
	for out, want := range map[string]string{
		"/opt/oros/oros-mok.der is already enrolled\n":                  "enrolled",
		"/opt/oros/oros-mok.der is already in the enrollment request\n": "pending",
		"/opt/oros/oros-mok.der is not enrolled\n":                      "",
		"EFI variables are not supported on this system\n":              "",
	} {
		if got := parseMokTest(out); got != want {
			t.Fatalf("%q: %q, want %q", out, got, want)
		}
	}
	for i := 0; i < 20; i++ {
		c, err := mokCode()
		if err != nil || len(c) != 8 || strings.Trim(c, "0123456789") != "" {
			t.Fatalf("code %q %v", c, err)
		}
	}
}

func TestBootArgsDropsNvidiaOptions(t *testing.T) {
	got := bootArgs("BOOT_IMAGE=/x boot=live quiet "+nvidiaArgs+" persistence live-media-path=/oros-system/A", "u", "B")
	for _, a := range strings.Fields(nvidiaArgs) {
		if strings.Contains(got, a) {
			t.Fatalf("%q kept in %q", a, got)
		}
	}
	if strings.Count(got, "${oros_gpu}") != 1 {
		t.Fatalf("GRUB's ${oros_gpu} missing or doubled: %q", got)
	}
	// an entry already written with the variable keeps it once
	if g := bootArgs(got, "u", "A"); strings.Count(g, "${oros_gpu}") != 1 {
		t.Fatalf("%q", g)
	}
}

func TestWriteGrubGPU(t *testing.T) {
	target := t.TempDir()
	if err := writeGrubGPU(target, true); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(target, "oros-system", "gpu.cfg"))
	if err != nil || !strings.Contains(string(b), `set oros_gpu="`+nvidiaArgs+`"`) {
		t.Fatalf("gpu.cfg %v %q", err, b)
	}
	if err := writeGrubGPU(target, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "oros-system", "gpu.cfg")); !os.IsNotExist(err) {
		t.Fatal("gpu.cfg kept")
	}
	if err := writeGrubGPU(target, false); err != nil {
		t.Fatal("removing twice fails:", err)
	}
}

func TestFetchPackChecks(t *testing.T) {
	dir := t.TempDir()
	old := nvidiaDir
	nvidiaDir = dir
	defer func() { nvidiaDir = old }()
	src := filepath.Join(t.TempDir(), "p.raw")
	data := []byte("not really a squashfs, but bytes with a known sum")
	_ = os.WriteFile(src, data, 0o644)
	pin := nvidiaPin{File: "orOS-USB-1-nvidia.raw", Size: int64(len(data)), SHA256: "0000000000000000000000000000000000000000000000000000000000000000"}
	dst := filepath.Join(dir, pin.File)
	if err := fetchPack(src, pin, dst, func(int64) {}); err == nil {
		t.Fatal("a pack with the wrong checksum was kept")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("damaged pack left behind")
	}
	pin.SHA256 = sha256hex(data)
	if err := fetchPack(src, pin, dst, func(int64) {}); err != nil {
		t.Fatal(err)
	}
	if !packOK(dst, pin.Size) {
		t.Fatal("pack not there")
	}
	// only the official release address is fetched
	pin.URL = "https://example.com/x.raw"
	if err := fetchPack("", pin, dst+"2", func(int64) {}); err == nil {
		t.Fatal("another address fetched")
	}
}

func sha256hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// NV-SAFE (2026-11-30): a module load that hangs in the kernel must not
// hold the start.
func TestStartForLeavesAHangingCommand(t *testing.T) {
	start := time.Now()
	if _, err := startFor(200*time.Millisecond, "sleep", "5"); err == nil || !strings.Contains(err.Error(), "did not finish") {
		t.Fatalf("err %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("waited for the command")
	}
	if out, err := startFor(5*time.Second, "echo", "ok"); err != nil || strings.TrimSpace(out) != "ok" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestGrubTryMarker(t *testing.T) {
	target := t.TempDir()
	if grubTried(target) {
		t.Fatal("marker without a start")
	}
	if err := grubTry(target, true); err != nil {
		t.Fatal(err)
	}
	if !grubTried(target) {
		t.Fatal("marker not written")
	}
	// installing or removing the driver starts without the old marker
	if err := writeGrubGPU(target, true); err != nil {
		t.Fatal(err)
	}
	if grubTried(target) {
		t.Fatal("gpu.cfg written, marker kept")
	}
	_ = grubTry(target, true)
	if err := grubTry(target, false); err != nil || grubTried(target) {
		t.Fatal("marker not removed", err)
	}
}

// A start without NVIDIA's options that finds gpu.try: the last start hung
// while loading the driver. It is turned off and not installed by itself.
func TestBootAfterAHangTurnsTheDriverOff(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "persistence", "sdb3")
	_ = os.MkdirAll(target, 0o755)
	_ = os.WriteFile(filepath.Join(target, "persistence.conf"), []byte("/home union\n"), 0o644)
	cmdline := filepath.Join(root, "cmdline")
	_ = os.WriteFile(cmdline, []byte("BOOT_IMAGE=/live/vmlinuz boot=live quiet persistence\n"), 0o644)
	oldP, oldC, oldD := persistenceRoot, procCmdline, nvidiaDir
	persistenceRoot, procCmdline, nvidiaDir = filepath.Join(root, "persistence"), cmdline, filepath.Join(root, "gpu")
	defer func() { persistenceRoot, procCmdline, nvidiaDir = oldP, oldC, oldD }()

	if err := writeGrubGPU(target, true); err != nil {
		t.Fatal(err)
	}
	nvidiaBoot() // no marker: nothing changes
	if _, err := os.Stat(filepath.Join(target, "oros-system", "gpu.cfg")); err != nil {
		t.Fatal("gpu.cfg removed without a hang")
	}
	if _, err := os.Stat(filepath.Join(nvidiaDir, nvidiaHungFile)); err == nil {
		t.Fatal("hang noted without one")
	}

	_ = grubTry(target, true)
	nvidiaBoot()
	if _, err := os.Stat(filepath.Join(nvidiaDir, nvidiaHungFile)); err != nil {
		t.Fatal("hang not noted:", err)
	}
	if os.Geteuid() == 0 {
		if _, err := os.Stat(filepath.Join(target, "oros-system", "gpu.cfg")); !os.IsNotExist(err) {
			t.Fatal("gpu.cfg kept after a hang")
		}
		if grubTried(target) {
			t.Fatal("marker kept")
		}
	}
	if st := nvidiaStatus(); st["hung"] != true {
		t.Fatalf("status %v", st)
	}
}

// NV-OPTS (2026-12-08): System update entries written before NVIDIA's
// driver came (beta.10) have no ${oros_gpu}; they get it once.
func TestMendBootCfg(t *testing.T) {
	p := filepath.Join(t.TempDir(), "boot.cfg")
	old := bootConfig([]bootEntry{
		{"orOS 0.1.0-beta.11", "B", "boot=live components quiet splash persistence live-media=/dev/disk/by-uuid/u-1 live-media-path=/oros-system/B toram=filesystem.squashfs"},
		{"orOS 0.1.0-beta.10 (previous)", "A", "boot=live components quiet persistence ${oros_gpu} live-media=/dev/disk/by-uuid/u-1 live-media-path=/oros-system/A toram=filesystem.squashfs"},
	})
	_ = os.WriteFile(p, []byte(old), 0o644)
	n, err := mendBootCfg(p)
	if err != nil || n != 1 {
		t.Fatalf("mended %d %v", n, err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "quiet splash persistence ${oros_gpu} live-media=/dev/disk/by-uuid/u-1 live-media-path=/oros-system/B") {
		t.Fatalf("%s", b)
	}
	if strings.Count(string(b), "${oros_gpu}") != 2 {
		t.Fatalf("%s", b)
	}
	if n, _ := mendBootCfg(p); n != 0 {
		t.Fatal("mended twice")
	}
	if n, err := mendBootCfg(p + ".none"); n != 0 || err != nil {
		t.Fatal("no boot.cfg", n, err)
	}
}

// NV-OPTS: the driver is installed but the start went without NVIDIA's
// options. The boot menu is mended; with nouveau loaded the driver waits
// and the panel is told why, without nouveau it loads at once.
func TestBootWithoutOptionsMendsTheMenu(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "persistence", "sdb3")
	_ = os.MkdirAll(filepath.Join(target, "oros-system"), 0o755)
	_ = os.WriteFile(filepath.Join(target, "persistence.conf"), []byte("/home union\n"), 0o644)
	cfg := filepath.Join(target, "oros-system", "boot.cfg")
	_ = os.WriteFile(cfg, []byte(bootConfig([]bootEntry{{"orOS 0.1.0-beta.11", "B", "boot=live quiet persistence live-media=/dev/disk/by-uuid/u-1 live-media-path=/oros-system/B"}})), 0o644)
	cmdline := filepath.Join(root, "cmdline")
	_ = os.WriteFile(cmdline, []byte("BOOT_IMAGE=/oros-system/B/vmlinuz boot=live quiet persistence live-media-path=/oros-system/B\n"), 0o644)
	oldP, oldC, oldD, oldR, oldN, oldE := persistenceRoot, procCmdline, nvidiaDir, nvidiaRunFile, nouveauModule, efiDir
	oldEsp := espDevice
	espDevice = func(string) string { return "" }
	defer func() { espDevice = oldEsp }()
	persistenceRoot, procCmdline, nvidiaDir = filepath.Join(root, "persistence"), cmdline, filepath.Join(root, "gpu")
	nvidiaRunFile, nouveauModule, efiDir = filepath.Join(root, "run.json"), filepath.Join(root, "nouveau"), root
	defer func() {
		persistenceRoot, procCmdline, nvidiaDir, nvidiaRunFile, nouveauModule, efiDir = oldP, oldC, oldD, oldR, oldN, oldE
	}()
	_ = os.MkdirAll(nvidiaDir, 0o755)
	if err := writeNvidiaState(nvidiaState{Version: "0.1.0-beta.12", File: "orOS-USB-0.1.0-beta.12-nvidia.raw"}); err != nil {
		t.Fatal(err)
	}

	_ = os.MkdirAll(nouveauModule, 0o755)
	nvidiaBoot()
	b, _ := os.ReadFile(cfg)
	if !strings.Contains(string(b), "persistence ${oros_gpu} live-media=") {
		t.Fatalf("boot.cfg not mended: %s", b)
	}
	if _, err := os.Stat(filepath.Join(target, "oros-system", "gpu.cfg")); err != nil {
		t.Fatal("gpu.cfg not written again")
	}
	var r nvidiaRun
	rb, _ := os.ReadFile(nvidiaRunFile)
	if json.Unmarshal(rb, &r) != nil || r.Loaded || !strings.Contains(r.Why, "boot menu") {
		t.Fatalf("run %s", rb)
	}

	// no nouveau: it goes on to load (here it stops at the missing pin)
	_ = os.Remove(nouveauModule)
	_ = os.Remove(nvidiaRunFile)
	nvidiaBoot()
	rb, _ = os.ReadFile(nvidiaRunFile)
	if json.Unmarshal(rb, &r) != nil || r.Why != "no pin" {
		t.Fatalf("run %s", rb)
	}
	if grubTried(target) {
		t.Fatal("marker left without a load")
	}
}

// NV-MODCONF (2026-12-12): the boot's file must never hide the pack's
// /usr/lib/modprobe.d/oros-nvidia.conf (aliases to Debian's module names
// and the options under them), nor set options under the short names.
func TestBootModprobeFileLeavesThePacksOwn(t *testing.T) {
	old := nvidiaModprobeConf
	nvidiaModprobeConf = filepath.Join(t.TempDir(), "modprobe.d", filepath.Base(old))
	defer func() { nvidiaModprobeConf = old }()
	if filepath.Base(old) == "oros-nvidia.conf" {
		t.Fatal("same name as the pack's file")
	}
	writeNvidiaModprobe()
	b, err := os.ReadFile(nvidiaModprobeConf)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "options ") || strings.HasPrefix(l, "alias ") {
			t.Fatalf("%q belongs to the pack", l)
		}
	}
	if !strings.Contains(string(b), "blacklist nouveau\n") {
		t.Fatalf("%s", b)
	}
}
