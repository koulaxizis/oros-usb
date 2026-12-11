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
//     holds gamemode, which keeps the processor at full speed (the same
//     governor games get).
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

	"github.com/godbus/dbus/v5"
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
	gamemodeHold = holdGamemode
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
	case *session:
		audioSession()
		return 0
	}
	fmt.Fprintln(os.Stderr, "usage: oros-system audio --session | --kernel on|off")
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
// forced buffer (PipeWire forgets it when it restarts) and the gamemode
// hold. It ends with labwc, like "oros-system idle".
func audioSession() {
	home, _ := os.UserHomeDir()
	parent := os.Getppid()
	var release func()
	defer func() {
		if release != nil {
			release()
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
		if s.Low && release == nil {
			r, err := gamemodeHold()
			if err != nil {
				logf("audio: gamemode: %v", err)
			} else {
				release = r
			}
		}
		if !s.Low && release != nil {
			release()
			release = nil
		}
		time.Sleep(3 * time.Second)
	}
}

// holdGamemode registers this process with gamemoded, which sets the
// processor's governor to performance until the hold is released or the
// process ends.
func holdGamemode() (func(), error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	obj := conn.Object("com.feralinteractive.GameMode", "/com/feralinteractive/GameMode")
	var r int32
	if err := obj.Call("com.feralinteractive.GameMode.RegisterGame", 0, int32(os.Getpid())).Store(&r); err != nil {
		conn.Close()
		return nil, err
	}
	if r != 0 {
		conn.Close()
		return nil, fmt.Errorf("gamemoded refused (%d)", r)
	}
	return func() {
		var x int32
		_ = obj.Call("com.feralinteractive.GameMode.UnregisterGame", 0, int32(os.Getpid())).Store(&x)
		conn.Close()
	}, nil
}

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
	if release, err := holdGamemode(); err != nil {
		check("gamemode hold", err)
	} else {
		out, _ := run("gamemoded", "-s")
		release()
		if !strings.Contains(out, "is active") {
			check("gamemode hold", fmt.Errorf("%s", strings.TrimSpace(out)))
		} else {
			check("gamemode hold", nil)
		}
	}
	out, _ = run("cat", preemptFile)
	info("preemption", out)
	b, _ := os.ReadFile(procCmdline)
	info("kernel options for audio", fmt.Sprint(kernelLowLatency(), " ", strings.TrimSpace(string(b))))
}
