package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestDeveloperMode: off by default, every command waits for the yes,
// only the offered images and safe names reach distrobox, and the
// terminal opens in the home folder or a box.
func TestDeveloperMode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var started [][]string
	oldStart, oldList := devStart, devListBoxes
	defer func() { devStart, devListBoxes = oldStart, oldList }()
	devStart = func(name string, args ...string) error {
		started = append(started, append([]string{name}, args...))
		return nil
	}
	devListBoxes = func() ([]devBox, error) { return []devBox{{Name: "work", Image: "x", State: "exited"}}, nil }

	if r := devStatus(); r["on"] != false {
		t.Fatalf("on by default: %v", r)
	}
	for _, r := range []reply{devTerminal(""), devCreate("box", "debian"), devRemoveBox("work")} {
		if r["ok"] != false {
			t.Fatalf("ran while off: %v", r)
		}
	}
	if len(started) != 0 {
		t.Fatalf("started while off: %v", started)
	}

	if r := devSet(true); r["on"] != true {
		t.Fatalf("not on: %v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "oros", "data", "developer.json")); !strings.Contains(string(b), `"on":true`) {
		t.Fatalf("not saved: %s", b)
	}
	if r := devTerminal(""); r["ok"] != true {
		t.Fatal(r)
	}
	if r := devTerminal("work"); r["ok"] != true {
		t.Fatal(r)
	}
	want := [][]string{
		{"foot", "--app-id=oros-terminal", "--working-directory=" + home},
		{"foot", "--app-id=oros-terminal", "--working-directory=" + home, "--title=work", "--", "distrobox", "enter", "work"},
	}
	if !reflect.DeepEqual(started, want) {
		t.Fatalf("terminal: %v", started)
	}

	for _, c := range []struct{ name, kind, err string }{
		{"Bad", "debian", "bad name"},
		{"a;rm", "debian", "bad name"},
		{"-x", "debian", "bad name"},
		{"box", "gentoo", "unknown kind"},
		{"work", "debian", "exists"},
	} {
		if r := devCreate(c.name, c.kind); r["ok"] != false || r["error"] != c.err {
			t.Fatalf("%v: %v", c, r)
		}
	}
	if r := devTerminal("../x"); r["ok"] != false {
		t.Fatal(r)
	}
	started = nil
	if r := devCreate("py", "fedora"); r["ok"] != true {
		t.Fatal(r)
	}
	if len(started) != 1 || !reflect.DeepEqual(started[0][1:], []string{"dev", "--create", "py", "--kind", "fedora"}) {
		t.Fatalf("create: %v", started)
	}
	if r := devCreate("py2", "fedora"); r["error"] != "busy" {
		t.Fatalf("second box at once: %v", r)
	}
	if r := devStatus(); r["making"] == nil {
		t.Fatalf("no progress: %v", r)
	}
	if a := devCreateArgs("py", "fedora"); !reflect.DeepEqual(a, []string{"create", "--yes", "--name", "py", "--image", "registry.fedoraproject.org/fedora:latest"}) {
		t.Fatal(a)
	}

	// Turning it off keeps the boxes (nothing is removed).
	if r := devSet(false); r["on"] != false {
		t.Fatal(r)
	}
}

func TestParseDevBoxes(t *testing.T) {
	out := `[{"Names":["web"],"Image":"docker.io/library/debian:stable","State":"running"},
	{"Names":["Weird Name"],"Image":"x","State":"exited"},
	{"Names":["api"],"Image":"docker.io/library/archlinux:latest","State":"exited"}]`
	b, err := parseDevBoxes([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 2 || b[0].Name != "api" || b[1].Name != "web" || b[1].State != "running" {
		t.Fatalf("%+v", b)
	}
	if b, _ := parseDevBoxes([]byte("[]")); b == nil || len(b) != 0 {
		t.Fatalf("empty list: %v", b)
	}
}
