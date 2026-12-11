package main

// Low latency for orOS Studio, orOS Bridge and REAPER (L1/L2, Chris
// 2026-12-11: «Με βελτιώσεις για ήχο, low latency κτλ.»).
//
// Always on, from the image: JACK programs run on PipeWire (pipewire-jack,
// /etc/ld.so.conf.d), the session and PipeWire may take realtime priority
// (rtkit, LimitRTPRIO in oros-session.service and user@.service), PipeWire
// allows buffers down to 32 frames and the usual sample rates
// (/etc/pipewire/pipewire.conf.d/50-oros-audio.conf), and USB sound
// interfaces never autosuspend (udev). None of this changes anything until
// a program asks for a small buffer.
//
// The switch, System › Sound › Low latency (Studio), lives in
// ~/oros/data/audio.json, the oros user's own file:
//
//   - "oros-system audio --session" (oros-kiosk) forces PipeWire's buffer
//     (clock.force-quantum, 64/128/256 frames) for every program while the
//     switch is on, puts it back when it goes off or PipeWire restarts, and
//     asks root ("oros-system audio --cpu on|off", sudo) to keep the
//     processor at full speed (cpufreq governor "performance"; the earlier
//     governor comes back when the switch goes off or the session ends).
//     Not through gamemode: gamemoded refused the session's own processes
//     in the boot test ("Unable to find executable for PID").
//   - The kernel part (L2, Chris: only with the switch, from the next
//     start): root's "oros-system audio --kernel on|off" (sudo) writes or
//     removes /oros-system/audio.cfg on the partition GRUB reads, which adds
//     audioArgs to ${oros_gpu}, the variable every boot entry already
//     carries (system updates and installed disks included). Right away it
//     also switches a PREEMPT_DYNAMIC kernel to full preemption through
//     debugfs where the kernel allows it; threadirqs (and rtirq's
//     priorities for the sound and USB interrupts) need the restart.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// audioArgs are the kernel options audio.cfg adds (L2).
	audioArgs      = "preempt=full threadirqs"
	audioGrubFile  = "audio.cfg"
	defaultQuantum = 128
	audioRate      = 48000
)

var (
	quantumChoices = []int{64, 128, 256}
	// files and commands the tests replace
	preemptFile = "/sys/kernel/debug/sched/preempt"
	pwMetadata  = func(args ...string) (string, error) { return run("pw-metadata", args...) }
	audioSudo   = func(on bool) (string, error) {
		return run("sudo", "-n", "/opt/oros/oros-system", "audio", "--kernel", onOff(on))
	}
	cpuSudo = func(on bool) (string, error) {
		return run("sudo", "-n", "/opt/oros/oros-system", "audio", "--cpu", onOff(on))
	}
	cpuGlob      = "/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_governor"
	governorSave = "/run/oros-audio-governor"
)

type audioSettings struct {
	Low     bool `json:"low"`
	Quantum int  `json:"quantum"`
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func audioFile(home string) string { return filepath.Join(home, "oros", "data", "audio.json") }

// readAudio reads the switch; anything broken falls back to off and 128.
func readAudio(home string) audioSettings {
	s := audioSettings{Quantum: defaultQuantum}
	b, err := os.ReadFile(audioFile(home))
	if err != nil {
		return s
	}
	var f audioSettings
	if json.Unmarshal(b, &f) != nil {
		return s
	}
	s.Low = f.Low
	if intIn(f.Quantum, quantumChoices) {
		s.Quantum = f.Quantum
	}
	return s
}

func writeAudio(home string, s audioSettings) error {
	p := audioFile(home)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(s)
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

var forceQuantumRe = regexp.MustCompile(`key:'clock\.force-quantum'\s+value:'(\d+)'`)

// forcedQuantum is PipeWire's forced buffer, 0 when none.
func forcedQuantum() int {
	out, err := pwMetadata("-n", "settings", "0", "clock.force-quantum")
	if err != nil {
		return -1
	}
	if m := forceQuantumRe.FindStringSubmatch(out); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// applyQuantum forces PipeWire's buffer (0 lets programs choose again).
func applyQuantum(n int) error {
	if out, err := pwMetadata("-n", "settings", "0", "clock.force-quantum", strconv.Itoa(n)); err != nil {
		return cmdErr("pw-metadata", out, err)
	}
	return nil
}

func wantQuantum(s audioSettings) int {
	if s.Low {
		return s.Quantum
	}
	return 0
}

// kernelLowLatency says whether this start has the kernel options.
func kernelLowLatency() bool {
	b, err := os.ReadFile(procCmdline)
	if err != nil {
		return false
	}
	f := " " + strings.Join(strings.Fields(string(b)), " ") + " "
	for _, a := range strings.Fields(audioArgs) {
		if !strings.Contains(f, " "+a+" ") {
			return false
		}
	}
	return true
}

// rtLimit is this process's realtime priority limit (/proc/self/limits).
func rtLimit() int {
	b, err := os.ReadFile("/proc/self/limits")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "Max realtime priority") {
			f := strings.Fields(strings.TrimPrefix(l, "Max realtime priority"))
			if len(f) > 0 {
				n, _ := strconv.Atoi(f[0])
				return n
			}
		}
	}
	return 0
}

func audioGet() reply {
	home, _ := os.UserHomeDir()
	s := readAudio(home)
	r := reply{"ok": true, "low": s.Low, "quantum": s.Quantum, "quantums": quantumChoices, "rate": audioRate,
		"forced": forcedQuantum(), "kernel": kernelLowLatency(), "rt": rtLimit(),
		"canKernel": persistenceTarget() != ""}
	if b, err := os.ReadFile("/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor"); err == nil {
		r["governor"] = strings.TrimSpace(string(b))
	}
	return r
}

// audioSet saves the switch and applies it at once; the kernel part asks
// root and takes effect from the next start.
func audioSet(on bool, quantum int) reply {
	home, _ := os.UserHomeDir()
	old := readAudio(home)
	s := audioSettings{Low: on, Quantum: old.Quantum}
	if quantum != 0 {
		if !intIn(quantum, quantumChoices) {
			return reply{"ok": false, "error": "unknown buffer size"}
		}
		s.Quantum = quantum
	}
	if err := writeAudio(home, s); err != nil {
		return reply{"ok": false, "error": err.Error()}
	}
	res := reply{"ok": true}
	if err := applyQuantum(wantQuantum(s)); err != nil {
		res["quantumError"] = err.Error()
	}
	if on != old.Low || on != kernelLowLatency() {
		if out, err := audioSudo(on); err != nil {
			res["kernelError"] = cmdErr("kernel", out, err).Error()
		}
	}
	res["restart"] = on != kernelLowLatency() && persistenceTarget() != ""
	return res
}

func audioMain(args []string) int {
	fs := flag.NewFlagSet("audio", flag.ContinueOnError)
	session := fs.Bool("session", false, "keep the switch applied while orOS runs")
	kernel := fs.String("kernel", "", "on or off: the kernel's low-latency options from the next start (root)")
	cpu := fs.String("cpu", "", "on or off: the processor at full speed (root)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	switch {
	case *kernel != "":
		if *kernel != "on" && *kernel != "off" {
			fmt.Fprintln(os.Stderr, "--kernel on|off")
			return 2
		}
		if err := audioKernel(*kernel == "on"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case *cpu != "":
		if *cpu != "on" && *cpu != "off" {
			fmt.Fprintln(os.Stderr, "--cpu on|off")
			return 2
		}
		if os.Geteuid() != 0 {
			fmt.Fprintln(os.Stderr, "needs root")
			return 1
		}
		if err := setGovernor(*cpu == "on"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case *session:
		audioSession()
		return 0
	}
	fmt.Fprintln(os.Stderr, "usage: oros-system audio --session | --kernel on|off | --cpu on|off")
	return 2
}

// audioKernel writes or removes audio.cfg (root) and switches preemption
// now where the kernel lets it.
func audioKernel(on bool) error {
	if os.Geteuid() != 0 {
		return errors.New("needs root")
	}
	if t := persistenceTarget(); t != "" {
		if err := writeGrubAudio(t, on); err != nil {
			return err
		}
	}
	mode := "voluntary"
	if on {
		mode = "full"
	}
	if err := os.WriteFile(preemptFile, []byte(mode), 0o644); err != nil {
		logf("audio: preemption %s now: %v (from the next start)", mode, err)
	}
	syscall.Sync()
	return nil
}

func grubAudioCfg() string {
	return "# Written by oros-system audio: System › Sound › Low latency (Studio). Delete to start without it.\n" +
		"set oros_gpu=\"${oros_gpu} " + audioArgs + "\"\n"
}

// writeGrubAudio writes or removes /oros-system/audio.cfg on the partition
// GRUB reads system updates from.
func writeGrubAudio(target string, on bool) error {
	dir, release, err := slotsDir(target)
	if err != nil {
		return err
	}
	defer release()
	base := filepath.Join(dir, updateDir)
	p := filepath.Join(base, audioGrubFile)
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(base, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p+".tmp", []byte(grubAudioCfg()), 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

// audioSession keeps the switch applied while the session lives: the
// forced buffer (PipeWire forgets it when it restarts) and the processor
// at full speed. It ends with labwc, like "oros-system idle", and gives
// the processor its earlier governor back.
func audioSession() {
	home, _ := os.UserHomeDir()
	parent := os.Getppid()
	fast := false
	setCPU := func(on bool) {
		if out, err := cpuSudo(on); err != nil {
			logf("audio: %v", cmdErr("cpu "+onOff(on), out, err))
		}
		fast = on
	}
	defer func() {
		if fast {
			setCPU(false)
		}
	}()
	for {
		if os.Getppid() != parent {
			return
		}
		s := readAudio(home)
		if want := wantQuantum(s); want != 0 {
			if got := forcedQuantum(); got >= 0 && got != want {
				if err := applyQuantum(want); err != nil {
					logf("audio: %v", err)
				}
			}
		}
		if s.Low != fast {
			setCPU(s.Low)
		}
		time.Sleep(3 * time.Second)
	}
}

// setGovernor (root) puts every processor on "performance" and keeps the
// governor it had in governorSave, or puts that governor back. A computer
// without cpufreq (a virtual machine) has nothing to set.
func setGovernor(on bool) error {
	files, _ := filepath.Glob(cpuGlob)
	if len(files) == 0 {
		return nil
	}
	want := "performance"
	if on {
		if _, err := os.Stat(governorSave); os.IsNotExist(err) {
			b, err := os.ReadFile(files[0])
			if err != nil {
				return err
			}
			if g := strings.TrimSpace(string(b)); g != "performance" {
				if err := os.WriteFile(governorSave, []byte(g), 0o644); err != nil {
					return err
				}
			}
		}
	} else {
		b, err := os.ReadFile(governorSave)
		if err != nil {
			return nil // nothing was changed
		}
		want = strings.TrimSpace(string(b))
		if !governorName.MatchString(want) {
			return fmt.Errorf("unknown governor %q", want)
		}
	}
	var first error
	for _, f := range files {
		if err := os.WriteFile(f, []byte(want), 0o644); err != nil && first == nil {
			first = err
		}
	}
	if !on && first == nil {
		os.Remove(governorSave)
	}
	return first
}

var governorName = regexp.MustCompile(`^[a-z_]{1,32}$`)

// selftestAudio checks the always-on parts and the switch inside the
// session (boot tests).
func selftestAudio(check func(string, error), info func(string, string)) {
	out, err := run("ldconfig", "-p")
	if err == nil && !strings.Contains(out, "pipewire-0.3/jack/libjack.so.0") {
		err = errors.New("libjack.so.0 is not PipeWire's")
	}
	check("JACK through PipeWire", err)
	if n := rtLimit(); n < 95 {
		check("realtime priority limit", fmt.Errorf("%d, want 95", n))
	} else {
		check("realtime priority limit "+strconv.Itoa(n), nil)
	}
	if err := applyQuantum(128); err != nil {
		check("forced buffer", err)
	} else if got := forcedQuantum(); got != 128 {
		check("forced buffer", fmt.Errorf("PipeWire says %d", got))
	} else {
		check("forced buffer 128", applyQuantum(0))
	}
	if files, _ := filepath.Glob(cpuGlob); len(files) == 0 {
		info("processor speed", "no cpufreq (virtual machine)")
	} else if out, err := cpuSudo(true); err != nil {
		check("processor at full speed", cmdErr("cpu on", out, err))
	} else {
		b, _ := os.ReadFile(files[0])
		g := strings.TrimSpace(string(b))
		out, err := cpuSudo(false)
		if err != nil {
			err = cmdErr("cpu off", out, err)
		} else if g != "performance" {
			err = fmt.Errorf("governor %s", g)
		}
		check("processor at full speed", err)
	}
	out, _ = run("cat", preemptFile)
	info("preemption", out)
	b, _ := os.ReadFile(procCmdline)
	info("kernel options for audio", fmt.Sprint(kernelLowLatency(), " ", strings.TrimSpace(string(b))))
}
