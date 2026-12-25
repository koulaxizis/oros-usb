package main

import (
	"os"
	"strings"
	"testing"
)

// LINK-1: web links from programs (orOS Drive's sign-in) open in orOS's
// own browser profile with the orOS add-on, never a plain Chromium.
func TestWebLinksOpenInOrOSProfile(t *testing.T) {
	for in, ok := range map[string]bool{
		"https://www.dropbox.com/oauth2/authorize?x=1": true, "http://127.0.0.1:47820/": true,
		"file:///etc/passwd": false, "javascript:alert(1)": false, "https://": false, "--disable-web-security": false,
	} {
		if _, got := webLink(in); got != ok {
			t.Errorf("%q: %v", in, got)
		}
	}
	d, err := os.ReadFile("../config/includes.chroot/usr/share/applications/oros-web.desktop")
	must(t, err)
	if !strings.Contains(string(d), "Exec=/opt/oros/oros-system web %U") || !strings.Contains(string(d), "x-scheme-handler/https") {
		t.Fatalf("desktop file:\n%s", d)
	}
	m, err := os.ReadFile("../config/includes.chroot/etc/xdg/mimeapps.list")
	must(t, err)
	for _, k := range []string{"x-scheme-handler/http=oros-web.desktop", "x-scheme-handler/https=oros-web.desktop"} {
		if !strings.Contains(string(m), k) {
			t.Errorf("mimeapps.list lacks %s", k)
		}
	}
	args := webArgs(t.TempDir(), "https://example.org/")
	if !strings.Contains(strings.Join(args, " "), "--user-data-dir=") {
		t.Fatalf("not orOS's profile: %v", args)
	}
}
