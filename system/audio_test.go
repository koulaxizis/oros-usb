package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAudioSettingsFallBack(t *testing.T) {
	home := t.TempDir()
	if s := readAudio(home); s.Low || s.Quantum != 128 {
		t.Fatalf("default %+v", s)
	}
	p := audioFile(home)
	_ = os.MkdirAll(filepath.Dir(p), 0o700)
	for body, want := range map[string]audioSettings{
		`{"low":true,"quantum":64}`:  {true, 64},
		`{"low":true,"quantum":100}`: {true, 128},  // not a choice
		`{"low":true,"quantum":"x"}`: {false, 128}, // broken file
		`not json`:                   {false, 128},
	} {
		_ = os.WriteFile(p, []byte(body), 0o600)
		if got := readAudio(home); got != want {
			t.Fatalf("%s: %+v, want %+v", body, got, want)
		}
	}
	if err := writeAudio(home, audioSettings{true, 256}); err != nil {
		t.Fatal(err)
	}
	if got := readAudio(home); got != (audioSettings{true, 256}) {
		t.Fatalf("round trip %+v", got)
	}
}

func TestForcedQuantum(t *testing.T) {
	old := pwMetadata
	defer func() { pwMetadata = old }()
	var set []string
	pwMetadata = func(args ...string) (string, error) {
		if len(args) == 5 {
			set = append(set, args[4])
			return "", nil
		}
		return "Found \"settings\" metadata 31\nupdate: id:0 key:'clock.force-quantum' value:'256' type:''\n", nil
	}
	if q := forcedQuantum(); q != 256 {
		t.Fatalf("got %d", q)
	}
	pwMetadata = func(args ...string) (string, error) { return "Found \"settings\" metadata 31\n", nil }
	if q := forcedQuantum(); q != 0 {
		t.Fatalf("none: %d", q)
	}
	pwMetadata = func(args ...string) (string, error) { return "", errors.New("no pipewire") }
	if q := forcedQuantum(); q != -1 {
		t.Fatalf("no PipeWire: %d", q)
	}
	pwMetadata = func(args ...string) (string, error) { set = append(set, args[len(args)-1]); return "", nil }
	if err := applyQuantum(wantQuantum(audioSettings{false, 64})); err != nil || set[len(set)-1] != "0" {
		t.Fatalf("off must clear the forced buffer: %v %v", err, set)
	}
	if err := applyQuantum(wantQuantum(audioSettings{true, 64})); err != nil || set[len(set)-1] != "64" {
		t.Fatalf("on: %v %v", err, set)
	}
}

func TestAudioSetSavesAndAsksRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldPW, oldSudo, oldCmd, oldRoot := pwMetadata, audioSudo, procCmdline, persistenceRoot
	defer func() { pwMetadata, audioSudo, procCmdline, persistenceRoot = oldPW, oldSudo, oldCmd, oldRoot }()
	persistenceRoot = filepath.Join(home, "none")
	procCmdline = filepath.Join(home, "cmdline")
	_ = os.WriteFile(procCmdline, []byte("boot=live quiet\n"), 0o644)
	forced := ""
	pwMetadata = func(args ...string) (string, error) {
		if len(args) == 5 {
			forced = args[4]
		}
		return "", nil
	}
	var asked []bool
	audioSudo = func(on bool) (string, error) { asked = append(asked, on); return "", nil }

	if r := audioSet(true, 64); r["ok"] != true || forced != "64" || len(asked) != 1 || !asked[0] {
		t.Fatalf("on: %v forced=%s asked=%v", r, forced, asked)
	}
	if r := audioSet(true, 100); r["ok"] != false {
		t.Fatalf("a buffer that is not offered must be refused: %v", r)
	}
	if r := audioSet(false, 0); r["ok"] != true || forced != "0" || asked[len(asked)-1] {
		t.Fatalf("off: %v forced=%s asked=%v", r, forced, asked)
	}
	if s := readAudio(home); s.Low || s.Quantum != 64 {
		t.Fatalf("saved %+v (the buffer stays chosen)", s)
	}
}

func TestKernelLowLatency(t *testing.T) {
	old := procCmdline
	defer func() { procCmdline = old }()
	procCmdline = filepath.Join(t.TempDir(), "cmdline")
	_ = os.WriteFile(procCmdline, []byte("boot=live quiet preempt=full threadirqs persistence\n"), 0o644)
	if !kernelLowLatency() {
		t.Fatal("both options are there")
	}
	_ = os.WriteFile(procCmdline, []byte("boot=live preempt=full\n"), 0o644)
	if kernelLowLatency() {
		t.Fatal("threadirqs is missing")
	}
}

func TestGrubAudioAddsToGPUVariable(t *testing.T) {
	cfg := grubAudioCfg()
	if !strings.Contains(cfg, `set oros_gpu="${oros_gpu} preempt=full threadirqs"`) {
		t.Fatalf("audio.cfg must extend ${oros_gpu}, which every entry carries:\n%s", cfg)
	}
	// A system update's entry asks GRUB again instead of keeping the
	// options of the start it was made from.
	got := bootArgs("BOOT_IMAGE=/x boot=live quiet preempt=full threadirqs nvidia-drm.modeset=1 persistence live-media-path=/oros-system/A", "u", "B")
	if strings.Contains(got, "preempt=") || strings.Contains(got, "threadirqs") || strings.Count(got, "${oros_gpu}") != 1 {
		t.Fatalf("args %q", got)
	}
}

func TestWriteGrubAudio(t *testing.T) {
	dir := t.TempDir()
	if err := writeGrubAudio(dir, true); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, updateDir, audioGrubFile)
	if b, err := os.ReadFile(p); err != nil || string(b) != grubAudioCfg() {
		t.Fatalf("%v %q", err, b)
	}
	if err := writeGrubAudio(dir, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("still there: %v", err)
	}
	if err := writeGrubAudio(dir, false); err != nil {
		t.Fatalf("removing twice: %v", err)
	}
}

func TestGovernorFullSpeedAndBack(t *testing.T) {
	dir := t.TempDir()
	var files []string
	for _, c := range []string{"cpu0", "cpu1"} {
		p := filepath.Join(dir, c, "cpufreq", "scaling_governor")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(p, []byte("schedutil\n"), 0o644)
		files = append(files, p)
	}
	oldGlob, oldSave := cpuGlob, governorSave
	cpuGlob = filepath.Join(dir, "cpu[0-9]*", "cpufreq", "scaling_governor")
	governorSave = filepath.Join(dir, "saved")
	defer func() { cpuGlob, governorSave = oldGlob, oldSave }()
	read := func(p string) string { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
	// off before on changes nothing
	if err := setGovernor(false); err != nil || read(files[0]) != "schedutil" {
		t.Fatalf("off first: %v %s", err, read(files[0]))
	}
	for i := 0; i < 2; i++ { // twice: the second on keeps the first saved governor
		if err := setGovernor(true); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		if read(f) != "performance" {
			t.Fatalf("%s = %s", f, read(f))
		}
	}
	if read(governorSave) != "schedutil" {
		t.Fatalf("saved %q", read(governorSave))
	}
	if err := setGovernor(false); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if read(f) != "schedutil" {
			t.Fatalf("back: %s = %s", f, read(f))
		}
	}
	if _, err := os.Stat(governorSave); !os.IsNotExist(err) {
		t.Fatal("saved governor left behind")
	}
	// a tampered save file is refused
	os.WriteFile(governorSave, []byte("x; rm -rf /"), 0o644)
	if err := setGovernor(false); err == nil {
		t.Fatal("bad governor name accepted")
	}
}
