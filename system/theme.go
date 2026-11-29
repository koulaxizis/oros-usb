package main

import "strings"

// orOS's light or dark for the rest of the computer (theme.set; the System
// extension sends it when orOS loads and whenever the theme changes).
// Chromium follows the desktop's colour scheme for its own windows and for
// the pages in them (prefers-color-scheme): on Linux it asks
// xdg-desktop-portal for org.freedesktop.appearance color-scheme and
// follows its SettingChanged signal at once. Here that portal is
// xdg-desktop-portal-gtk (portals.conf), which reads GNOME's
// org.gnome.desktop.interface color-scheme from dconf. So the Internet
// window, its tabs and address bar, and the GTK and Flatpak programs turn
// dark or light with orOS, without a restart, and the choice stays in
// dconf (~/.config/dconf, on the persistence partition) for the next start.
// Without this the session had no colour scheme at all, read as light
// (Chris 2026-11-29).

const (
	themeSchema = "org.gnome.desktop.interface"
	themeKey    = "color-scheme"
)

// gsettings runs the gsettings tool; tests replace it.
var gsettings = func(args ...string) (string, error) { return run("gsettings", args...) }

// colorScheme is GNOME's value for orOS's theme: "default" is light to
// the portal (and works with every version of the schema).
func colorScheme(theme string) (string, bool) {
	switch theme {
	case "dark":
		return "prefer-dark", true
	case "light":
		return "default", true
	}
	return "", false
}

func setTheme(theme string) reply {
	want, ok := colorScheme(theme)
	if !ok {
		return reply{"ok": false, "error": "unknown theme"}
	}
	// Written only when it differs: every write wakes every program that
	// listens, and orOS sends the theme at each start.
	if out, err := gsettings("get", themeSchema, themeKey); err == nil && strings.Trim(strings.TrimSpace(out), "'") == want {
		return reply{"ok": true}
	}
	if out, err := gsettings("set", themeSchema, themeKey, want); err != nil {
		logf("theme %s: %s", theme, strings.TrimSpace(out))
		return fail(err, out)
	}
	// The boot test (scripts/test-boot.sh) looks for this line.
	logf("theme %s: color-scheme %s", theme, want)
	return reply{"ok": true, "changed": true}
}
