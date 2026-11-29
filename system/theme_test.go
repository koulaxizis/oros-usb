package main

import (
	"errors"
	"strings"
	"testing"
)

// orOS's theme reaches the desktop colour scheme that Chromium and the
// GTK programs follow through the portal (theme.go), written only when it
// changes.
func TestThemeSetsColorScheme(t *testing.T) {
	stored := "'default'"
	var calls []string
	old := gsettings
	gsettings = func(args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		if args[0] == "get" {
			return stored + "\n", nil
		}
		stored = "'" + args[3] + "'"
		return "", nil
	}
	defer func() { gsettings = old }()

	if r := handle(request{Cmd: "theme.set", Theme: "dark"}); r["ok"] != true || r["changed"] != true {
		t.Fatalf("dark: %v", r)
	}
	if stored != "'prefer-dark'" {
		t.Fatalf("stored %s", stored)
	}
	if want := "set org.gnome.desktop.interface color-scheme prefer-dark"; calls[len(calls)-1] != want {
		t.Fatalf("last call %q, want %q", calls[len(calls)-1], want)
	}
	calls = nil
	if r := handle(request{Cmd: "theme.set", Theme: "dark"}); r["ok"] != true || r["changed"] != nil {
		t.Fatalf("dark again: %v", r)
	}
	if len(calls) != 1 {
		t.Fatalf("the same theme wrote again: %v", calls)
	}
	if r := handle(request{Cmd: "theme.set", Theme: "light"}); r["ok"] != true || stored != "'default'" {
		t.Fatalf("light: %v, stored %s", r, stored)
	}
	calls = nil
	if r := handle(request{Cmd: "theme.set", Theme: "red"}); r["ok"] != false || len(calls) != 0 {
		t.Fatalf("unknown theme: %v %v", r, calls)
	}
}

func TestThemeReportsAFailedWrite(t *testing.T) {
	old := gsettings
	gsettings = func(args ...string) (string, error) {
		if args[0] == "get" {
			return "", errors.New("no schema")
		}
		return "No such schema “org.gnome.desktop.interface”", errors.New("exit status 1")
	}
	defer func() { gsettings = old }()
	if r := handle(request{Cmd: "theme.set", Theme: "dark"}); r["ok"] != false {
		t.Fatalf("want a failure, got %v", r)
	}
}
