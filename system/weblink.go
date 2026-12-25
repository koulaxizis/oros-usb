package main

// LINK-1 (USB beta.20 laptop test, Chris 2026-12-25): orOS Drive's sign-in
// page, opened with xdg-open, came up in a plain Chromium with a profile of
// its own and none of orOS's add-ons, so the orOS Passwords add-on was not
// there to fill the Dropbox sign-in. The image now names "oros-system web"
// (/usr/share/applications/oros-web.desktop, /etc/xdg/mimeapps.list) as the
// handler of web links, so every link a program opens (orOS Drive, Claude
// desktop, a Flathub program through the portal) comes up in the Internet
// window: orOS's own browser profile, with the orOS add-on.

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// webLink is a link this command opens: http and https only (a file:// or
// javascript: link from another program is not opened in orOS's profile).
func webLink(s string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	return u.String(), true
}

// webMain is "oros-system web URL…".
func webMain(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: oros-system web URL")
		return 2
	}
	bad := 0
	for _, a := range args {
		link, ok := webLink(a)
		if !ok {
			fmt.Fprintln(os.Stderr, "not a web link:", a)
			bad++
			continue
		}
		if r := openWeb(link); r["ok"] != true {
			fmt.Fprintln(os.Stderr, r["error"])
			bad++
		}
	}
	if bad > 0 {
		return 1
	}
	return 0
}
