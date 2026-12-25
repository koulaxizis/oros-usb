package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type request struct {
	Cmd string `json:"cmd"`
	// Since is the last Fn key change the page showed (osd.wait, osd.go).
	Since int64 `json:"since,omitempty"`
	// TrayRev is the tray list the page has (windows.list, tray.go).
	TrayRev string `json:"trayRev,omitempty"`
	// Lang is orOS's language (en, el, de) for the programs it starts.
	Lang string `json:"lang,omitempty"`
	// Tidy is the File automations settings (tidy.go), for tidy.set.
	Tidy     json.RawMessage `json:"tidy,omitempty"`
	SSID     string          `json:"ssid,omitempty"`
	Password string          `json:"password,omitempty"`
	On       bool            `json:"on,omitempty"`
	Value    int             `json:"value,omitempty"`
	Disk     string          `json:"disk,omitempty"`
	// Dir is a disk to back up to, or a backup to put back (backup.go).
	Dir      string `json:"dir,omitempty"`
	KeepData bool   `json:"keepData,omitempty"`
	// Beside installs into the free space next to Windows (beside.go).
	Beside bool `json:"beside,omitempty"`
	// Passphrase encrypts the installed disk's data (install.start).
	Passphrase string `json:"passphrase,omitempty"`
	Zone       string `json:"zone,omitempty"`
	Mac        string `json:"mac,omitempty"`
	Printer    string `json:"printer,omitempty"`
	// URI, Driver, Info and Address add a printer (printers.add,
	// printers.go): a device printers.find listed with its driver, or an
	// address the person typed.
	URI     string `json:"uri,omitempty"`
	Driver  string `json:"driver,omitempty"`
	Info    string `json:"info,omitempty"`
	Address string `json:"address,omitempty"`
	// Web is orOS's own part of a problem report (Settings › System ›
	// Report a problem, already shown to the person).
	Web string `json:"web,omitempty"`
	// Model is a local AI model (ai.install, ai.forget; ai.go).
	Model string `json:"model,omitempty"`
	// ID is a software center entry (soft.*; soft.go).
	ID string `json:"id,omitempty"`
	// Kid is the page's id for its screen lock record (lockbio.go); Text
	// the line a prompt shows (unused here: fprintd has no window).
	Kid  string `json:"kid,omitempty"`
	Text string `json:"text,omitempty"`
	// Desk is the System panel's desktop choices (desk.set; desk.go).
	Desk json.RawMessage `json:"desk,omitempty"`
	// Awake comes with the watchdog's ping: orOS's Keep awake is on
	// (<html data-oros-awake="1">, Quick settings), so swayidle waits.
	Awake bool `json:"awake,omitempty"`
	// Job: a long orOS job runs (<html data-oros-awake-job="1">), so the
	// computer must not sleep; the screen may go dark (awakejob.go).
	Job bool `json:"job,omitempty"`
	// Cats are Free up space category ids (clean.go); every path is
	// built here.
	Cats []string `json:"cats,omitempty"`
	// App and Title name a window, Page is the orOS page's own title
	// (windows.*; windows.go).
	App   string `json:"app,omitempty"`
	Title string `json:"title,omitempty"`
	Page  string `json:"page,omitempty"`
	// Theme is orOS's light or dark (theme.set; theme.go).
	Theme string `json:"theme,omitempty"`
	// Path is a file from Downloads that winplug.status offered
	// (winplug.add; winplug.go).
	Path string `json:"path,omitempty"`
	// Profile is a power profile (power.profile; power.go).
	Profile string `json:"profile,omitempty"`
	// Box and Kind name a developer mode Linux box and what it is
	// (dev.*; dev.go). Kind is also power.at's action (powerat.go).
	Box  string `json:"box,omitempty"`
	Kind string `json:"kind,omitempty"`
	// Langs are the language codes whose spell checking the person added
	// in orOS (dicts.set; dicts.go).
	Langs []string `json:"langs,omitempty"`
}

type reply map[string]any

// serveHost speaks Chromium's native messaging protocol: each message is a
// 32-bit length in native byte order followed by that much JSON.
func serveHost(in io.Reader, out io.Writer) error {
	if b, err := os.ReadFile("/proc/cmdline"); err == nil {
		logf("system %s slot=%q", currentVersion(), runningSlot(string(b)))
	}
	r := bufio.NewReader(in)
	for {
		var n uint32
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if n > 1<<20 {
			return fmt.Errorf("message too large: %d", n)
		}
		buf := make([]byte, n)
		if _, err := io.ReadFull(r, buf); err != nil {
			return err
		}
		var req request
		var res reply
		if err := json.Unmarshal(buf, &req); err != nil {
			res = reply{"ok": false, "error": "bad request"}
		} else {
			res = handle(req)
		}
		b, _ := json.Marshal(res)
		if err := binary.Write(out, binary.LittleEndian, uint32(len(b))); err != nil {
			return err
		}
		if _, err := out.Write(b); err != nil {
			return err
		}
	}
}

func handle(req request) reply {
	// The watchdog's ping and the window list (windows.go) come every few
	// seconds; logging them would bury the rest.
	if req.Cmd != "ping" && req.Cmd != "windows.list" && req.Cmd != "windows.fill" && req.Cmd != "osd.wait" {
		logf("cmd %s", req.Cmd)
	}
	switch req.Cmd {
	case "ping":
		return ping(req.Awake, req.Job)
	case "osd.wait":
		return osdWait(req.Since)
	case "bridge.code":
		return reply{"ok": true, "code": bridgeCode()}
	case "theme.set":
		return setTheme(req.Theme)
	case "dicts.list":
		// The Software Center's Languages shelf: which languages' browser
		// dictionaries are on this stick.
		home, err := os.UserHomeDir()
		if err != nil {
			return fail(err, "")
		}
		have := []string{}
		for c := range readDictsState(home).Langs {
			have = append(have, c)
		}
		sort.Strings(have)
		return map[string]any{"ok": true, "have": have}
	case "dicts.set":
		home, err := os.UserHomeDir()
		if err != nil {
			return fail(err, "")
		}
		return dictsSet(home, req.Langs)
	case "status":
		return status()
	case "wifi.scan":
		out, err := run("nmcli", "-t", "-f", "IN-USE,SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", "yes")
		if err != nil {
			return fail(err, out)
		}
		return reply{"ok": true, "networks": parseWifiList(out)}
	case "wifi.connect":
		if req.SSID == "" {
			return reply{"ok": false, "error": "no network"}
		}
		args := []string{"--wait", "30", "device", "wifi", "connect", req.SSID}
		if req.Password != "" {
			args = append(args, "password", req.Password)
		}
		out, err := run("nmcli", args...)
		if err != nil {
			return fail(err, out)
		}
		return reply{"ok": true}
	case "wifi.radio":
		state := "off"
		if req.On {
			state = "on"
		}
		out, err := run("nmcli", "radio", "wifi", state)
		if err != nil {
			return fail(err, out)
		}
		return reply{"ok": true}
	case "volume.set":
		v := req.Value
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		out, err := run("wpctl", "set-volume", "@DEFAULT_AUDIO_SINK@", fmt.Sprintf("%.2f", float64(v)/100))
		if err != nil {
			return fail(err, out)
		}
		_, _ = run("wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "0")
		return reply{"ok": true}
	case "winplug.status":
		return winplugStatus()
	case "winplug.install":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return winplugInstall()
	case "winplug.add":
		return winplugAdd(req.Path)
	case "winplug.remove":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return winplugRemove()
	case "drive.status":
		return driveStatus()
	case "drive.open":
		return driveOpen()
	case "drive.rename":
		return driveRename()
	case "reaper.status":
		return reaperStatus()
	case "reaper.install":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return reaperInstall()
	case "reaper.open":
		return reaperOpen()
	case "reaper.remove":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return reaperRemove()
	case "audio.get":
		return audioGet()
	case "audio.set":
		return audioSet(req.On, req.Value)
	case "volume.mute":
		m := "0"
		if req.On {
			m = "1"
		}
		out, err := run("wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", m)
		if err != nil {
			return fail(err, out)
		}
		return reply{"ok": true}
	case "power.off", "power.reboot":
		action := "poweroff"
		if req.Cmd == "power.reboot" {
			action = "reboot"
		}
		out, err := run("systemctl", action)
		if err != nil {
			return fail(err, out)
		}
		return reply{"ok": true}
	case "power.sleep":
		return suspend()
	case "power.at":
		// Shut down later (powerat.go): an action from a fixed set and seconds.
		return powerAtSchedule(req.Kind, req.Value)
	case "power.cancel":
		return powerAtCancel()
	case "power.timer":
		return powerAtStatus()
	case "sysinfo":
		// The Computer card in orOS Settings › Device (sysinfo.go).
		return sysInfoReply()
	case "clean.cats":
		// Free up space (clean.go): what this computer offers.
		return reply{"ok": true, "cats": cleanAvailable()}
	case "clean.scan", "clean.run":
		if len(req.Cats) == 0 || len(req.Cats) > len(cleanOrder) {
			return fail(errors.New("no categories"), "")
		}
		if req.Cmd == "clean.scan" {
			return cleanScan(req.Cats)
		}
		return cleanRun(req.Cats)
	case "tidy.get":
		return tidyGet()
	case "tidy.set":
		return tidySet(req.Tidy, req.Lang)
	case "tidy.now":
		return tidyNow()
	case "desk.get":
		return deskGet()
	case "desk.set":
		return deskSet(req.Desk)
	case "display.list":
		return displayList()
	case "display.set", "display.cycle":
		return displaySet(req.Desk, req.Cmd == "display.cycle")
	case "session.restart":
		return sessionRestart()
	case "screenshot":
		return screenshot()
	case "update.check":
		return checkUpdate()
	case "update.start":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return startRoot("update", "--yes")
	case "update.status":
		return readProgress(updateProgressFile)
	case "update.auto.get":
		return sysUpdateGet()
	case "update.auto.set":
		return sysUpdateSet(req.On)
	case "time.get":
		return timeGet()
	case "time.zone":
		return timeZone(req.Zone)
	case "power.profiles":
		return powerProfiles()
	case "power.profile":
		return powerProfileSet(req.Profile)
	case "power.saver":
		return powerSaver(req.On)
	case "brightness.set":
		return setBrightness(req.Value)
	case "night.set":
		return nightSet(req.Value)
	case "bt.list":
		return btList()
	case "bt.scan":
		return btScan()
	case "bt.power":
		return btPower(req.On)
	case "bt.pair":
		return btPair(req.Mac)
	case "bt.pairStatus":
		return btPairStatus()
	case "bt.visible":
		return btVisible()
	case "bt.ask":
		return btAskNow()
	case "bt.answer":
		return btAnswer(req.ID, req.On)
	case "obex.answer":
		return obexAnswer(req.ID, req.On)
	case "bt.connect", "bt.disconnect", "bt.forget":
		return btDo(strings.TrimPrefix(req.Cmd, "bt."), req.Mac)
	case "printers.list":
		return printersList()
	case "printers.test":
		return printTest(req.Printer)
	case "printers.find":
		return printersFind()
	case "printers.add":
		return printersAdd(req.URI, req.Driver, req.Info, req.Address)
	case "printers.remove":
		return printersRemove(req.Printer)
	case "smartcard.list":
		return smartcardList()
	case "firmware.status":
		return firmwareStatus()
	case "firmware.check":
		return firmwareCheck()
	case "firmware.update":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return firmwareUpdate(req.ID)
	case "web.open":
		return openWeb(webHome())
	case "tor.open":
		return openTor()
	case "tor.status":
		return torStatus()
	case "tor.remove":
		return removeTor()
	case "ai.status":
		return aiStatus()
	case "ai.start":
		return aiStart()
	case "ai.install", "ai.forget", "ai.remove", "ai.gpu":
		// The models are shared by everyone on the stick and take gigabytes:
		// only the owner adds or removes them.
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		switch req.Cmd {
		case "ai.install":
			return aiInstall(req.Model)
		case "ai.forget":
			return aiForget(req.Model)
		case "ai.gpu":
			return aiSetGPU(req.On)
		}
		return aiRemove()
	case "gpu.status":
		return gpuStatus()
	case "gpu.offload":
		// a setting of the computer, like the AI's graphics card switch
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return gpuSetOffload(req.On)
	case "nvidia.status":
		return nvidiaStatus()
	case "nvidia.progress":
		return readProgress(nvidiaProgressFile)
	case "nvidia.install", "nvidia.remove":
		// the computer's driver, for everybody on the stick
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		if req.Cmd == "nvidia.install" {
			_ = os.Remove(nvidiaProgressFile)
			return startRoot("nvidia", "--install")
		}
		return startRoot("nvidia", "--remove")
	case "games.disk":
		return gamesDiskStatus()
	case "games.diskSet":
		// a disk of the computer, for everybody on the stick
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return gamesDiskSet(req.Disk)
	case "console.status":
		return consoleStatus()
	case "console.start":
		return consoleStart()
	case "console.boot":
		// how the computer starts, for everybody on the stick
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return consoleSetBoot(req.On)
	case "proton.status":
		return protonStatus()
	case "proton.update", "proton.auto", "proton.remove":
		// Steam's tools, like the programs: the owner's (proton.go)
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		switch req.Cmd {
		case "proton.auto":
			return protonSetAuto(req.On)
		case "proton.remove":
			return protonRemove()
		}
		return protonStart()
	case "soft.list":
		return softList()
	case "appimage.list":
		return appImageList()
	case "appimage.open":
		return appImageOpen(req.Path, req.Lang)
	case "soft.open":
		return softOpen(req.ID, req.Lang)
	case "lang.set":
		return langSet(req.Lang)
	case "soft.need":
		return softNeed(req.ID)
	case "soft.install", "soft.remove", "soft.update", "soft.addon":
		// Programs and add-ons are the computer's, for everybody on the
		// stick, like the local AI's models.
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		if req.Cmd == "soft.addon" {
			return addonSet(req.ID, req.On)
		}
		return softStart(strings.TrimPrefix(req.Cmd, "soft."), req.ID)
	case "windows.list", "windows.show", "windows.hide", "windows.fill":
		return windowsHost(req)
	case "notify.act":
		return notifyAct(req.ID)
	case "tray.activate", "tray.menu", "tray.event":
		return trayCmd(req)
	case "claude.status":
		return claudeStatus()
	case "claude.install":
		return claudeInstall()
	case "claude.open":
		return claudeOpen()
	case "claude.remove":
		return claudeRemove()
	case "bio.state", "bio.seal", "bio.open", "bio.clear":
		return bioHost(req)
	case "report":
		return report(req.Web)
	case "disks.list":
		return disksList()
	case "disks.open":
		return diskOpen(req.Disk)
	case "disks.mount":
		return diskMount(req.Disk)
	case "disks.close":
		return diskClose(req.Disk)
	case "install.disks":
		disks, err := installTargets()
		if err != nil {
			return fail(err, "")
		}
		return reply{"ok": true, "disks": disks}
	case "install.start":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return startInstall(req)
	case "games.tools":
		return gameToolsStatus()
	case "games.toolsInstall":
		if !ownerOnly() {
			return reply{"ok": false, "error": "owner only"}
		}
		return gameToolsStart()
	case "games.overlay":
		return gameOverlay(req.On)
	case "dev.status":
		return devStatus()
	case "dev.set":
		return devSet(req.On)
	case "dev.terminal":
		return devTerminal(req.Box)
	case "dev.create":
		return devCreate(req.Box, req.Kind)
	case "dev.remove":
		return devRemoveBox(req.Box)
	case "backup.list":
		return backupList()
	case "backup.start", "backup.restore":
		return backupStart(req.Cmd == "backup.restore", req.Dir)
	case "winmove.start":
		return winMoveStart(req.Dir)
	case "winmove.status":
		home, _ := os.UserHomeDir()
		return readProgress(winMoveProgressFile(home))
	case "backup.status":
		home, _ := os.UserHomeDir()
		return readProgress(backupProgressFile(home))
	case "install.status":
		return readProgress(progressFile)
	}
	return reply{"ok": false, "error": "unknown command"}
}

// ping tells oros-session's watchdog that the orOS window has painted and
// its page still runs. OROS_ALIVE (set by oros-session, passed on by
// Chromium) names a file in RAM, so the stick is not written every few
// seconds.
func ping(awake, job bool) reply {
	awakeMark(awake)
	jobMark(job && !awake)
	res := reply{"ok": true}
	if c := bridgeCode(); c != "" {
		res["bridgeCode"] = c
	}
	// The screen went off where labwc cannot turn it off (desk.go).
	if _, err := os.Stat(blankFile()); err == nil {
		res["blank"] = true
	}
	// programs' notifications for orOS (notify.go)
	if l := takeNotices(); len(l) > 0 {
		res["notices"] = l
	}
	// a file a phone sends, waiting for a yes (obex.go)
	if a := obexAskNow(); a != nil {
		res["btFile"] = a
	}
	p := os.Getenv("OROS_ALIVE")
	if p == "" {
		return res
	}
	if err := os.WriteFile(p, []byte(strconv.FormatInt(time.Now().UnixNano(), 10)+"\n"), 0o600); err != nil {
		return fail(err, "")
	}
	return res
}

// bridgeCode is orOS Bridge's open pairing code, or "". oros-session starts
// the bridge with --code-file $OROS_BRIDGE_CODE (in RAM); the file holds six
// digits and a newline while Studio waits for the code and is gone otherwise.
// The System extension shows it over orOS, since the bridge has no window here.
func bridgeCode() string {
	p := os.Getenv("OROS_BRIDGE_CODE")
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	c := strings.TrimSpace(string(b))
	if len(c) != 6 || strings.Trim(c, "0123456789") != "" {
		return ""
	}
	return c
}

func fail(err error, out string) reply {
	msg := strings.TrimSpace(out)
	if msg == "" {
		msg = err.Error()
	}
	if i := strings.LastIndex(msg, "Error: "); i >= 0 {
		msg = msg[i+7:]
	}
	return reply{"ok": false, "error": msg}
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func status() reply {
	res := reply{"ok": true}
	if out, err := run("nmcli", "-t", "-f", "WIFI", "radio"); err == nil {
		res["wifiOn"] = strings.TrimSpace(out) == "enabled"
	}
	if out, err := run("nmcli", "-t", "-f", "IN-USE,SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", "no"); err == nil {
		for _, n := range parseWifiList(out) {
			if n.InUse {
				res["wifi"] = n
			}
		}
	}
	if out, err := run("nmcli", "-t", "-f", "TYPE,STATE", "device"); err == nil {
		res["wired"] = strings.Contains(out, "ethernet:connected")
	}
	if out, err := run("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@"); err == nil {
		if v, muted, ok := parseVolume(out); ok {
			res["volume"] = v
			res["muted"] = muted
		}
	}
	if b := battery(); b != nil {
		res["battery"] = b
	}
	if v, ok := brightness(); ok {
		res["brightness"] = v
	}
	// orOS's Night Light changes the screen's own colours here (night.go).
	res["night"] = nightAvailable()
	res["zone"] = currentZone()
	res["canInstall"] = liveMedium() != "" && !installedSystem()
	// Another user than the owner is signed in: the extension hides the
	// system update and the install (and handle refuses them).
	res["notOwner"] = !ownerOnly()
	// A system update waiting for the next start (also one the automatic
	// update downloaded, updateauto.go): the extension offers a restart.
	if v := updateReady(updateProgressFile); v != "" {
		res["updateReady"] = v
	}
	// orOS's Storage card (orOS STORE-1): free and total bytes of the
	// disk that holds the home folder (where orOS keeps its data).
	if home, err := os.UserHomeDir(); err == nil {
		if free, total, ok := diskSpace(home); ok {
			res["disk"] = map[string]int64{"free": free, "total": total}
		}
	}
	return res
}

// diskSpace: bytes free for this user and the disk's size.
func diskSpace(dir string) (free, total int64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil || st.Blocks == 0 {
		return 0, 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize), true
}

type network struct {
	SSID   string `json:"ssid"`
	Signal int    `json:"signal"`
	Secure bool   `json:"secure"`
	InUse  bool   `json:"inUse"`
}

// splitTerse splits one line of "nmcli -t" output, where ':' inside a
// value is written as "\:".
func splitTerse(line string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\\' && i+1 < len(line) {
			i++
			cur.WriteByte(line[i])
			continue
		}
		if c == ':' {
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	return append(out, cur.String())
}

// parseWifiList keeps one entry per network name, the strongest, and drops
// hidden networks.
func parseWifiList(out string) []network {
	best := map[string]int{}
	var list []network
	for _, line := range strings.Split(out, "\n") {
		f := splitTerse(line)
		if len(f) < 4 || f[1] == "" {
			continue
		}
		sig, _ := strconv.Atoi(f[2])
		n := network{SSID: f[1], Signal: sig, Secure: f[3] != "" && f[3] != "--", InUse: f[0] == "*"}
		if i, ok := best[n.SSID]; ok {
			if n.InUse || (n.Signal > list[i].Signal && !list[i].InUse) {
				list[i] = n
			}
			continue
		}
		best[n.SSID] = len(list)
		list = append(list, n)
	}
	return list
}

var volRe = regexp.MustCompile(`Volume:\s*([0-9.]+)(\s*\[MUTED\])?`)

func parseVolume(out string) (int, bool, bool) {
	m := volRe.FindStringSubmatch(out)
	if m == nil {
		return 0, false, false
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false, false
	}
	return int(f*100 + 0.5), m[2] != "", true
}

func battery() reply {
	paths, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	for _, p := range paths {
		c, err := os.ReadFile(filepath.Join(p, "capacity"))
		if err != nil {
			continue
		}
		pct, _ := strconv.Atoi(strings.TrimSpace(string(c)))
		st, _ := os.ReadFile(filepath.Join(p, "status"))
		return reply{"percent": pct, "charging": strings.TrimSpace(string(st)) == "Charging"}
	}
	return nil
}

func startInstall(req request) reply {
	if req.Disk == "" || !regexp.MustCompile(`^[a-z0-9]+$`).MatchString(req.Disk) {
		return reply{"ok": false, "error": "no disk"}
	}
	args := []string{"-n", "/opt/oros/oros-system", "install", "--disk", "/dev/" + req.Disk, "--yes"}
	if req.Beside {
		args = append(args, "--beside")
	}
	if req.KeepData {
		home, _ := os.UserHomeDir()
		args = append(args, "--home", home)
	}
	if req.Passphrase != "" {
		if err := checkPassphrase(req.Passphrase); err != nil {
			return reply{"ok": false, "error": err.Error()}
		}
		args = append(args, "--encrypt")
	}
	cmd := exec.Command("sudo", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	// The passphrase goes through a pipe, never on the command line. It is
	// written before the start and fits the pipe's buffer, so the installer
	// gets it even after this short-lived host process has gone.
	if req.Passphrase != "" {
		r, w, err := os.Pipe()
		if err != nil {
			return fail(err, "")
		}
		_, werr := w.Write([]byte(req.Passphrase + "\n"))
		w.Close()
		if werr != nil {
			r.Close()
			return fail(werr, "")
		}
		cmd.Stdin = r
		defer r.Close()
	}
	// Its steps go to a log file, not a pipe: the installer outlives this
	// short-lived host process, and writing to a closed pipe would stop it.
	if f := logFile("install.log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	time.Sleep(300 * time.Millisecond)
	return reply{"ok": true}
}

func readProgress(file string) reply {
	b, err := os.ReadFile(file)
	if err != nil {
		return reply{"ok": true, "running": false}
	}
	var p progress
	_ = json.Unmarshal(b, &p)
	return reply{"ok": true, "running": !p.Done, "progress": p}
}

// checkUpdate compares the running system with the latest release.
func checkUpdate() reply {
	cur := currentVersion()
	r := reply{"ok": true, "current": cur, "canUpdate": persistenceTarget() != ""}
	m, err := fetchManifest(updateURL)
	if errors.Is(err, errNoRelease) {
		r["available"] = false
		return r
	}
	if err != nil {
		return fail(err, "")
	}
	r["latest"] = m.Version
	r["size"] = m.size()
	r["available"] = m.Version != cur
	return r
}

// startRoot runs oros-system as root through the narrow sudo rule, in
// the background; it outlives this short-lived host process.
func startRoot(args ...string) reply {
	cmd := exec.Command("sudo", append([]string{"-n", "/opt/oros/oros-system"}, args...)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if f := logFile(args[0] + ".log"); f != nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	go func() { _ = cmd.Wait() }()
	time.Sleep(300 * time.Millisecond)
	return reply{"ok": true}
}

func webUserDir(home string) string {
	dir, _ := signedInUser(home)
	return dir
}

// ownerOnly: with users on the stick, the system update and the install
// to a disk are the owner's (they change the computer for everybody).
func ownerOnly() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, owner := signedInUser(home)
	return owner
}

// The Internet button's first page: orOS's Start page (startpage/,
// orOS 5.33 and later: favourites from Bookmarks, search, the Tor button)
// when the orOS this stick serves has it, otherwise DuckDuckGo.
var (
	webStart    = "http://localhost:47800/startpage/"
	webFallback = "https://duckduckgo.com/"
)

func webHome() string {
	c := http.Client{Timeout: 800 * time.Millisecond}
	r, err := c.Get(webStart)
	if err != nil {
		return webFallback
	}
	r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return webFallback
	}
	return webStart
}

// webBrowser and webArgs open a normal Chromium window for the web, with
// tabs and an address bar. labwc shows it over orOS; closing it brings orOS
// back. It opens in orOS's own browser profile (the launcher's
// <user folder>/profile), so it joins the browser that shows orOS: the
// orOS add-on there fills and saves Passwords logins on the web pages and
// reaches the orOS window to do it. Sites therefore share the browser's
// storage with the orOS window, as in any browser with orOS in a tab.
var webBrowser = "/usr/bin/chromium"

// browserFeatures are the Chromium features the orOS window starts with
// (oros-session FEATURES): the screen through PipeWire, and video decoding
// and encoding on the graphics card through VA-API (VAAPI-1). The Internet
// window shares the orOS window's browser, so both lists must match.
const browserFeatures = "WebRTCPipeWireCapturer,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder,VaapiVideoDecodeLinuxGL,VaapiVideoEncoder"

// webExtensions are the extensions the orOS window starts with
// (oros-session ARGS): the System extension, the orOS add-on with its
// address preset to this stick (scripts/addon.sh) and uBlock Origin Lite
// (scripts/ubol.sh), which runs from oros-session's writable copy in
// ~/oros/ubol (Chromium writes its indexed rules into the folder). The
// browser loads them when it starts; the Internet window lists them too,
// for the case it is the first window on the profile. Missing ones (a
// build without them) are left out.
var webExtensions = func(home string) []string {
	return []string{"/opt/oros/system-ext", "/opt/oros/addon", filepath.Join(home, "oros", "ubol")}
}

// webProfile is the signed-in user's orOS browser profile (users.go and
// the launcher's browserCandidates).
func webProfile(home string) string {
	return filepath.Join(webUserDir(home), "profile")
}

func webArgs(home, url string) []string {
	args := []string{
		"--ozone-platform=wayland",
		"--user-data-dir=" + webProfile(home),
		"--no-first-run",
		"--enable-features=" + browserFeatures,
		"--disable-features=Translate",
		"--enable-logging=stderr",
		"--new-window",
	}
	// oros-session's watchdog turned the GPU off for the orOS window after
	// it stayed blank; the Internet window would stay blank the same way.
	if os.Getenv("OROS_GPU_OFF") == "1" {
		args = append(args, "--disable-gpu")
	}
	var ext []string
	for _, d := range webExtensions(home) {
		if _, err := os.Stat(filepath.Join(d, "manifest.json")); err == nil {
			ext = append(ext, d)
		}
	}
	if len(ext) > 0 {
		args = append(args, "--load-extension="+strings.Join(ext, ","))
	}
	return append(args, url)
}

func openWeb(url string) reply {
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err, "")
	}
	data := filepath.Join(home, "oros", "data")
	if err := os.MkdirAll(webProfile(home), 0o700); err != nil {
		return fail(err, "")
	}
	cmd := exec.Command(webBrowser, webArgs(home, url)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	// The browser's own messages, to find out why a window did not open.
	if f, err := os.Create(filepath.Join(data, "web.log")); err == nil {
		cmd.Stdout, cmd.Stderr = f, f
		defer f.Close()
	}
	if err := cmd.Start(); err != nil {
		return fail(err, "")
	}
	// The browser outlives this short-lived host process.
	go func() { _ = cmd.Wait() }()
	return reply{"ok": true}
}

// logFile opens a fresh log in ~/oros/data for a background job.
func logFile(name string) *os.File {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	f, err := os.Create(filepath.Join(home, "oros", "data", name))
	if err != nil {
		return nil
	}
	fmt.Fprintf(f, "== %s\n", time.Now().Format(time.RFC3339))
	return f
}

// logf keeps a short log next to orOS's data; the boot test reads it to
// see that the extension reached this host.
func logf(format string, a ...any) {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	dir := filepath.Join(home, "oros", "data")
	if _, err := os.Stat(dir); err != nil {
		return
	}
	p := filepath.Join(dir, "oros-system.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 256<<10 {
		_ = os.Remove(p)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, a...))
}
