package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func repoCatalog(t *testing.T) catalog {
	t.Helper()
	b, err := os.ReadFile("../catalog/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := parseCatalog(b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The catalog in the repository is valid, every entry has its three
// languages, orOS's own come first and the game stores are there.
func TestRepoCatalog(t *testing.T) {
	c := repoCatalog(t)
	if c.Items[0].Kind != "builtin" {
		t.Errorf("orOS's own apps come first, got %s", c.Items[0].ID)
	}
	for _, it := range c.Items {
		for _, lang := range []string{"en", "el"} {
			if it.Name[lang] == "" || it.Summary[lang] == "" {
				t.Errorf("%s: no %s text", it.ID, lang)
			}
		}
	}
	for _, m := range c.Models {
		if m.Licence == "" || m.By == "" || m.MinMemGiB <= 0 {
			t.Errorf("model %s: licence, maker and memory needed", m.Name)
		}
		for _, lang := range []string{"en", "el"} {
			if m.Summary[lang] == "" {
				t.Errorf("model %s: no %s text", m.Name, lang)
			}
		}
		for _, q := range aiModels {
			if q.Name == m.Name {
				t.Errorf("model %s is already offered", m.Name)
			}
		}
	}
	for _, id := range []string{"com.valvesoftware.Steam", "com.heroicgameslauncher.hgl", "io.itch.itch"} {
		if _, ok := c.item(id, "flatpak"); !ok {
			t.Errorf("%s missing", id)
		}
	}
}

func TestParseCatalogRefuses(t *testing.T) {
	bad := []string{
		`{"version":2,"items":[]}`,
		`{"version":1,"items":[{"id":"com.x.Y; rm -rf","kind":"flatpak","mb":1,"name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"com.x.Y","kind":"flatpak","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"ABCDEFGHIJKLMNOPABCDEFGHIJKLMNOP","kind":"addon","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"steam","kind":"builtin","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"ai","kind":"builtin","name":{"en":"x"}},{"id":"ai","kind":"builtin","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"ai","kind":"builtin"}]}`,
		`{"version":1,"items":[{"id":"x","kind":"deb","name":{"en":"x"}}]}`,
		`{"version":1,"items":[],"models":[{"name":"../x","mb":1}]}`,
		`{"version":1,"items":[],"models":[{"name":"x:1b","mb":0}]}`,
		// SC-1: every entry has a shelf, and orOS apps are plain ids.
		`{"version":1,"items":[{"id":"ai","kind":"builtin","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"ai","kind":"builtin","category":"office","name":{"en":"x"}}]}`,
		`{"version":1,"items":[{"id":"ai","kind":"builtin","category":"ai","name":{"en":"x"},"oros":[{"app":"../x","name":{"en":"x"}}]}]}`,
		`{"version":1,"items":[{"id":"ai","kind":"builtin","category":"ai","name":{"en":"x"},"oros":[{"app":"assistant"}]}]}`,
	}
	for _, b := range bad {
		if _, err := parseCatalog([]byte(b)); err == nil {
			t.Errorf("accepted %s", b)
		}
	}
}

func TestFlathubFilter(t *testing.T) {
	c := repoCatalog(t)
	f := flathubFilter(c)
	lines := strings.Split(strings.TrimSpace(f), "\n")
	if lines[0] != "deny app/*" {
		t.Fatalf("filter starts %q", lines[0])
	}
	n := 0
	for _, it := range c.Items {
		if it.Kind == "flatpak" {
			n++
			if !strings.Contains(f, "\nallow app/"+it.ID+"\n") {
				t.Errorf("%s not allowed", it.ID)
			}
		}
		// SC-4: a tool from Flathub (Blender) is allowed by its own id
		if v := linuxVia(it); v != nil && v.Via == "flatpak" {
			n++
			if !strings.Contains(f, "\nallow app/"+v.Ref+"\n") {
				t.Errorf("tool %s (%s) not allowed", it.ID, v.Ref)
			}
		}
	}
	if len(lines) != n+1 {
		t.Errorf("%d lines for %d apps", len(lines), n)
	}
	if strings.Contains(f, "runtime/") {
		t.Error("runtimes must stay allowed")
	}
}

func TestParseFlatpakList(t *testing.T) {
	m := parseFlatpakList("com.valvesoftware.Steam\t1.0.0.82\nio.itch.itch\t\n\nApplication ID\tVersion\n")
	if m["com.valvesoftware.Steam"] != "1.0.0.82" || len(m) != 2 {
		t.Fatalf("%v", m)
	}
	if _, ok := m["io.itch.itch"]; !ok {
		t.Fatal("itch missing")
	}
}

func TestFlatpakPercent(t *testing.T) {
	for _, c := range []struct {
		line string
		step string
		pct  int
		ok   bool
	}{
		{"Installing 1/4… ████▌ 37%  2.1 MB/s  00:12", "installing", 10, true},
		{"Installing 4/4… 100%", "installing", 99, true},
		{"Updating 2/3…", "updating", 34, true},
		{"Uninstalling 1/1…", "uninstalling", 2, true},
		{"Looking for matches…", "", 0, false},
		{"Installing 5/4…", "", 0, false},
	} {
		step, pct, ok := flatpakPercent(c.line)
		if ok != c.ok || step != c.step || pct != c.pct {
			t.Errorf("%q: %q %d %v", c.line, step, pct, ok)
		}
	}
}

func TestScanLinesCR(t *testing.T) {
	adv, tok, _ := scanLinesCR([]byte("a 1%\rb 2%\n"), false)
	if adv != 5 || string(tok) != "a 1%" {
		t.Fatalf("%d %q", adv, tok)
	}
}

func TestAddonPolicy(t *testing.T) {
	c := repoCatalog(t)
	var addon string
	for _, it := range c.Items {
		if it.Kind == "addon" {
			addon = it.ID
			break
		}
	}
	if addon == "" {
		t.Fatal("no add-on in the catalog")
	}
	dir := t.TempDir()
	list := filepath.Join(dir, "data", "addons.json")
	// a valid id that is not in the catalog never reaches the policy
	other := strings.Repeat("a", 32)
	if err := writeAddonList(list, map[string]bool{addon: true, other: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(list+".x", []byte(`{"on":["../../etc"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if len(readAddonList(list+".x")) != 0 {
		t.Error("a bad id was read")
	}
	b := addonPolicy(c, readAddonList(list))
	var p map[string][]string
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	want := addon + ";https://clients2.google.com/service/update2/crx"
	if len(p["ExtensionInstallForcelist"]) != 1 || p["ExtensionInstallForcelist"][0] != want {
		t.Fatalf("%v", p)
	}
	pol := filepath.Join(dir, "policies", "managed", "oros-addons.json")
	if err := writeAddonPolicy(pol, b); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(pol); string(got) != string(b) {
		t.Fatal("policy not written")
	}
	if l, _ := os.ReadDir(filepath.Dir(pol)); len(l) != 1 {
		t.Fatalf("%d files in the policy folder", len(l))
	}
	if addonPolicy(c, map[string]bool{other: true}) != nil {
		t.Fatal("policy for no catalog add-on")
	}
	if err := writeAddonPolicy(pol, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pol); !os.IsNotExist(err) {
		t.Fatal("empty policy kept")
	}
	if err := writeAddonPolicy(pol, nil); err != nil {
		t.Fatal("removing twice", err)
	}
}

// The models the catalog adds are offered and can be installed by name.
func TestCatalogModelsOffered(t *testing.T) {
	old := catalogFile
	defer func() { catalogFile = old }()
	catalogFile = "../catalog/catalog.json"
	c := repoCatalog(t)
	for _, m := range c.Models {
		if mb, ok := aiModelMB(m.Name); !ok || mb != m.MB {
			t.Errorf("%s: %d %v", m.Name, mb, ok)
		}
	}
	if _, ok := aiModelMB("llama3:8b"); ok {
		t.Error("a model outside the catalog")
	}
}

// Proton Mail Bridge is in the catalog as a program (not a game store),
// and every program that starts with the session is a catalog app.
func TestBackgroundApps(t *testing.T) {
	c := repoCatalog(t)
	it, ok := c.item("ch.protonmail.protonmail-bridge", "flatpak")
	if !ok || it.Section != "apps" {
		t.Fatalf("Proton Mail Bridge: %v %q", ok, it.Section)
	}
	for _, id := range backgroundIDs() {
		if _, ok := c.item(id, "flatpak"); !ok {
			t.Errorf("%s starts with the session but is not a catalog app", id)
		}
		for _, a := range backgroundApps[id] {
			if !strings.HasPrefix(a, "--") {
				t.Errorf("%s: argument %q", id, a)
			}
		}
	}
	if !strings.Contains(flathubFilter(c), "allow app/ch.protonmail.protonmail-bridge\n") {
		t.Error("Bridge not allowed by the Flathub filter")
	}
}

// TestFlatpakListKeepsTheLastGoodOne: a "flatpak list" that fails while
// another install runs returns the last list, not an empty one (the
// Settings page jumped while programs installed, beta.14 report).
func TestFlatpakListKeepsTheLastGoodOne(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "flatpak")
	ok := "#!/bin/sh\nprintf 'com.valvesoftware.Steam\\t1.0\\n'\n"
	if err := os.WriteFile(bin, []byte(ok), 0o755); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(dir, "flatpak-list.txt")
	oldBin, oldCache := flatpakBin, flatpakListCache
	flatpakBin, flatpakListCache = bin, func() string { return cache }
	t.Cleanup(func() { flatpakBin, flatpakListCache = oldBin, oldCache })

	if m := flatpakInstalled(); m["com.valvesoftware.Steam"] != "1.0" {
		t.Fatalf("first list: %v", m)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if m := flatpakInstalled(); m["com.valvesoftware.Steam"] != "1.0" {
		t.Fatalf("list while flatpak fails: %v", m)
	}
}

// TestProgramThatCannotStartSaysWhy: "Open" on a program that ends at
// once with an error answers with its last lines; one that keeps running
// counts as opened (beta.14: three programs "never opened", silently).
func TestProgramThatCannotStartSaysWhy(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, "oros", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad")
	if err := os.WriteFile(bad, []byte("#!/bin/sh\necho 'bwrap: No permissions to create new namespace' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := startProgram(softShell, "soft-run.log", 5*time.Second, nil, bad, "com.example.App", "/bin/true")
	if r["ok"] != false || !strings.Contains(r["error"].(string), "No permissions to create new namespace") {
		t.Fatalf("bad program: %v", r)
	}
	b, _ := os.ReadFile(filepath.Join(home, "oros", "data", "soft-run.log"))
	if !strings.Contains(string(b), "== exit 1") {
		t.Fatalf("log:\n%s", b)
	}
	slow := filepath.Join(dir, "slow")
	if err := os.WriteFile(slow, []byte("#!/bin/sh\nsleep 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if r := startProgram(softShell, "soft-run.log", 200*time.Millisecond, nil, slow, "com.example.App", "/bin/true"); r["ok"] != true {
		t.Fatalf("running program: %v", r)
	}
	if r := startProgram(softShell, "soft-run.log", 5*time.Second, nil, "/bin/true", "x", "/bin/true"); r["ok"] != true {
		t.Fatalf("program that ended well: %v", r)
	}
}

// Programs open in orOS's language (the session itself stays C.UTF-8);
// the session's own programs use the last language orOS opened one in.
func TestProgramsOpenInOrOSLanguage(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LANG", "C.UTF-8")
	must(t, os.MkdirAll(filepath.Join(home, "oros", "data"), 0o700))
	old := localeExists
	defer func() { localeExists = old }()
	localeExists = func(string) bool { return true }
	has := func(env []string, want string) bool {
		for _, e := range env {
			if e == want {
				return true
			}
		}
		return false
	}
	if env := programEnv(""); !has(env, "LANG=C.UTF-8") {
		t.Fatal("no language yet: the session's own")
	}
	if env := programEnv("el"); !has(env, "LANG=el_GR.UTF-8") || has(env, "LANG=C.UTF-8") {
		t.Fatalf("el: %v", env)
	}
	if env := programEnv(""); !has(env, "LANG=el_GR.UTF-8") {
		t.Fatal("the session's programs keep the last language")
	}
	if env := programEnv("xx"); !has(env, "LANG=el_GR.UTF-8") {
		t.Fatal("an unknown language changes nothing")
	}
}

// SC-1 (Software Center, Chris 2026-12-18): every catalog entry sits on a
// shelf, and the programs that orOS's own apps cover name those apps, so
// the center shows orOS's first.
func TestCatalogShelvesAndOrosFirst(t *testing.T) {
	c := repoCatalog(t)
	first := map[string]string{"reaper": "studio", "winplug": "studio", "ai": "assistant", "claude": "assistant", "ch.protonmail.protonmail-bridge": "mail"}
	for _, it := range c.Items {
		if !validCategory(it.Category) {
			t.Errorf("%s: shelf %q", it.ID, it.Category)
		}
		if it.Kind == "flatpak" && it.Section == "games" && it.Category != "games" {
			t.Errorf("%s: a game store off the games shelf", it.ID)
		}
		if it.Kind == "addon" && it.Category != "privacy" {
			t.Errorf("%s: add-ons sit on the privacy shelf", it.ID)
		}
		for _, o := range it.Oros {
			for _, lang := range []string{"en", "el"} {
				if o.Name[lang] == "" {
					t.Errorf("%s: orOS app %s has no %s name", it.ID, o.App, lang)
				}
			}
		}
		if want, ok := first[it.ID]; ok && (len(it.Oros) == 0 || it.Oros[0].App != want) {
			t.Errorf("%s: orOS's %s first, got %v", it.ID, want, it.Oros)
		}
	}
}

// TestFlatpakProgramsComeInGreek: setting up Flathub also tells flatpak
// to download English and Greek translations (FP-LANG): it ran with
// LC_ALL=C and so brought English only.
func TestFlatpakProgramsComeInGreek(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "args.txt")
	bin := filepath.Join(dir, "flatpak")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >> "+log+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	filter := filepath.Join(dir, "flathub.filter")
	if err := os.WriteFile(filter, []byte("allow app/org.example.App\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldBin, oldCheck := flatpakBin, flathubCheck
	flatpakBin, flathubCheck = bin, filter
	t.Cleanup(func() { flatpakBin, flathubCheck = oldBin, oldCheck })
	if err := flathubRemote(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "--user config --set languages en;el") {
		t.Fatalf("flatpak was not told the languages:\n%s", b)
	}
}

// PROG-LANG (beta.18 laptop, 2026-12-23): the orOS page says its language
// at start, so programs orOS starts on its own run in it even before one
// was opened from the Software Center (no ~/oros/data folder yet either),
// and Flatpak is told the languages also when its remote came earlier.
func TestPageLanguageReachesProgramsAndFlatpak(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LANG", "C.UTF-8")
	old := localeExists
	defer func() { localeExists = old }()
	localeExists = func(string) bool { return true }
	dir := t.TempDir()
	log := filepath.Join(dir, "args.txt")
	bin := filepath.Join(dir, "flatpak")
	must(t, os.WriteFile(bin, []byte("#!/bin/sh\necho \"$*\" >> "+log+"\n"), 0o755))
	oldBin := flatpakBin
	flatpakBin = bin
	t.Cleanup(func() { flatpakBin = oldBin })

	if r := langSet("de"); r["ok"] != false {
		t.Fatalf("unknown language: %v", r)
	}
	if r := langSet("el"); r["ok"] != true {
		t.Fatalf("lang.set el: %v", r)
	}
	b, err := os.ReadFile(filepath.Join(home, "oros", "data", "program-lang"))
	if err != nil || strings.TrimSpace(string(b)) != "el" {
		t.Fatalf("program-lang: %q %v", b, err)
	}
	found := false
	for _, e := range programEnv("") {
		found = found || e == "LANG=el_GR.UTF-8"
	}
	if !found {
		t.Fatal("a program started on its own does not get Greek")
	}
	a, _ := os.ReadFile(log)
	if !strings.Contains(string(a), "--user config --set languages en;el") {
		t.Fatalf("flatpak was not told the languages:\n%s", a)
	}
}
