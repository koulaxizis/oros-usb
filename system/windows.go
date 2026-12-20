package main

// Open windows in orOS's top bar (WIN-1, Chris 2026-11-29: Claude and the
// Internet window covered orOS, could not be minimized, and once minimized
// there was no way back). labwc gives Claude, the Internet window and the
// programs a title bar with Minimize (rc.xml); the System extension shows
// a button for each of them in orOS's top bar, and a press brings the
// window back (wayland.go reads and moves them).
//
//   windows.list  {page: the orOS page's own title} -> the windows
//                 besides orOS, and whether orOS sits on half the screen
//   windows.show  {app, title, page} -> back from minimized, in front
//   windows.hide  {app, title, page} -> minimized
//   windows.fill  orOS takes the whole screen again when no Claude window
//                 is on screen beside it
//
// "oros-system windows --fill" does the last one for the small shells
// around Claude and the programs, when they end.

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// wlDo is wlWindows; tests replace it.
var wlDo = wlWindows

// winEntry is what the page gets for one window.
type winEntry struct {
	App   string  `json:"app"`
	Title string  `json:"title"`
	Kind  string  `json:"kind"`           // claude, web, tor or program
	Name  catText `json:"name,omitempty"` // a program's name from the catalog
	Min   bool    `json:"min"`
}

// chromiumApps are the app ids of the browser's normal windows (the
// Internet window; google-chrome for CI).
var chromiumApps = map[string]bool{"chromium": true, "chromium-browser": true, "google-chrome": true}

// isOrosWindow: orOS's own window is the browser's app window for
// localhost:47800 (Chromium names an --app window's app id after its
// address, "chrome-localhost…"). Where a browser gives it its plain app
// id, the title tells: the page's own title, or orOS's ("orOS", "<app> · orOS").
func isOrosWindow(t toplevel, page string) bool {
	a := strings.ToLower(t.App)
	if strings.HasPrefix(a, "chrome-localhost") || strings.HasPrefix(a, "chrome-127.0.0.1") {
		return true
	}
	if !chromiumApps[a] {
		return false
	}
	if page != "" && t.Title == page {
		return true
	}
	return t.Title == "orOS" || strings.HasSuffix(t.Title, " · orOS")
}

func winKind(t toplevel) string {
	a := strings.ToLower(t.App)
	switch {
	case strings.HasPrefix(a, "claude"):
		return "claude"
	case chromiumApps[a]:
		return "web"
	case strings.Contains(a, "tor browser"), strings.Contains(a, "torbrowser"), strings.Contains(a, "tor-browser"):
		return "tor"
	}
	return "program"
}

// winEntries are the windows the bar shows: everything but orOS itself
// and windows with neither a name nor a title.
func winEntries(list []toplevel, page string, c catalog) []winEntry {
	out := []winEntry{}
	for _, t := range list {
		if isOrosWindow(t, page) || (t.App == "" && t.Title == "") {
			continue
		}
		e := winEntry{App: t.App, Title: t.Title, Kind: winKind(t), Min: t.Min}
		if e.Kind == "program" {
			if it, ok := c.item(t.App, "flatpak"); ok {
				e.Name = it.Name
			}
		}
		out = append(out, e)
	}
	return out
}

// winFind picks the window the page meant: the same app id and title,
// otherwise the only window of that app (a browser's title follows its
// page, so it may have changed since the list).
func winFind(list []toplevel, app, title, page string) (toplevel, bool) {
	var same []toplevel
	for _, t := range list {
		if t.App != app || isOrosWindow(t, page) {
			continue
		}
		if t.Title == title {
			return t, true
		}
		same = append(same, t)
	}
	if len(same) == 1 {
		return same[0], true
	}
	return toplevel{}, false
}

// orosTiled: orOS shares the screen (Claude beside it) instead of filling it.
func orosTiled(list []toplevel, page string) (toplevel, bool) {
	for _, t := range list {
		if isOrosWindow(t, page) {
			return t, !t.Max && !t.Full && !t.Min
		}
	}
	return toplevel{}, false
}

func claudeOnScreen(list []toplevel) bool {
	for _, t := range list {
		if winKind(t) == "claude" && !t.Min {
			return true
		}
	}
	return false
}

// fillPlan maximizes orOS when it sits on half the screen with no Claude
// window shown beside it.
func fillPlan(page string) func([]toplevel) []wlReq {
	return func(list []toplevel) []wlReq {
		o, tiled := orosTiled(list, page)
		if !tiled || claudeOnScreen(list) {
			return nil
		}
		return []wlReq{{o.id, tlSetMaximized}}
	}
}

func windowsHost(req request) reply {
	switch req.Cmd {
	case "windows.list":
		list, err := wlDo(nil)
		if err != nil {
			return winFail(err)
		}
		c, _ := loadCatalog()
		_, tiled := orosTiled(list, req.Page)
		res := reply{"ok": true, "windows": winEntries(list, req.Page, c), "tiled": tiled, "claude": claudeOnScreen(list)}
		// the programs' tray icons (tray.go), when they changed
		if rev, tray := trayForPage(); rev != req.TrayRev {
			res["trayRev"], res["tray"] = rev, tray
		}
		return res
	case "windows.show", "windows.hide":
		found := false
		_, err := wlDo(func(list []toplevel) []wlReq {
			t, ok := winFind(list, req.App, req.Title, req.Page)
			if !ok {
				return nil
			}
			found = true
			if req.Cmd == "windows.hide" {
				return []wlReq{{t.id, tlSetMinimized}}
			}
			if t.Min {
				return []wlReq{{t.id, tlUnsetMinimized}, {t.id, tlActivate}}
			}
			return []wlReq{{t.id, tlActivate}}
		})
		if err != nil {
			return winFail(err)
		}
		if !found {
			return reply{"ok": false, "error": "window closed"}
		}
		return reply{"ok": true}
	case "windows.fill":
		if _, err := wlDo(fillPlan(req.Page)); err != nil {
			return winFail(err)
		}
		return reply{"ok": true}
	}
	return reply{"ok": false, "error": "unknown command"}
}

func winFail(err error) reply {
	if errors.Is(err, errNoWindowList) {
		return reply{"ok": false, "error": err.Error(), "none": true}
	}
	return fail(err, "")
}

// windowsMain is "oros-system windows --fill" (the shells around Claude
// and the programs) and "--list" (CI and a look by hand).
func windowsMain(args []string) int {
	fl := flag.NewFlagSet("windows", flag.ContinueOnError)
	fill := fl.Bool("fill", false, "orOS takes the whole screen when no Claude window is beside it")
	list := fl.Bool("list", false, "print the open windows")
	show := fl.String("show", "", "bring back the window with this app id")
	hide := fl.String("hide", "", "minimize the window with this app id")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	var err error
	switch {
	case *fill:
		_, err = wlDo(fillPlan(""))
	case *list:
		var l []toplevel
		if l, err = wlDo(nil); err == nil {
			for _, t := range l {
				fmt.Printf("%s\t%s\tmax=%v min=%v active=%v full=%v oros=%v\n", t.App, t.Title, t.Max, t.Min, t.Active, t.Full, isOrosWindow(t, ""))
			}
		}
	case *show != "" || *hide != "":
		cmd, app := "windows.show", *show
		if *hide != "" {
			cmd, app = "windows.hide", *hide
		}
		if r := windowsHost(request{Cmd: cmd, App: app}); r["ok"] != true {
			err = fmt.Errorf("%v", r["error"])
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: oros-system windows --list | --fill | --show APP | --hide APP")
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// QUIET-1 (beta.15 first boot, Chris 2026-12-20: "Bridge and the VPN
// opened in full screen in front of me, not letting me do anything else"):
// now that Flatpak programs start (Proton Mail Bridge shows its window on
// a first start whatever --no-window says) and forced add-ons install
// (an add-on's welcome page), windows that open by themselves in the first
// quietFor after login are minimized, so orOS stays in front. They wait in
// orOS's top bar (one press brings them back) and Alt+Tab. orOS, Claude
// and windows already there are left alone; each program is minimized
// once, so one the person brings back stays.
var quietFor = 45 * time.Second
var quietEvery = time.Second

// quietPlan minimizes the windows that are new since before, once per app.
func quietPlan(before, done map[string]bool) func([]toplevel) []wlReq {
	return func(list []toplevel) []wlReq {
		var out []wlReq
		for _, t := range list {
			k := t.App + "\x00" + t.Title
			if before[k] || done[t.App] || t.Min || isOrosWindow(t, "") || winKind(t) == "claude" || (t.App == "" && t.Title == "") {
				continue
			}
			done[t.App] = true
			out = append(out, wlReq{t.id, tlSetMinimized})
		}
		return out
	}
}

// quietLogin runs the plan for quietFor (soft --session, at every start).
func quietLogin() {
	list, err := wlDo(nil)
	if err != nil {
		return
	}
	before := map[string]bool{}
	for _, t := range list {
		before[t.App+"\x00"+t.Title] = true
	}
	done := map[string]bool{}
	for end := time.Now().Add(quietFor); time.Now().Before(end); time.Sleep(quietEvery) {
		if _, err := wlDo(quietPlan(before, done)); err != nil {
			return
		}
	}
}
