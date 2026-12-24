package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A fake oros-models: the catalogue and gzipped dictionaries.
func dictsServer(t *testing.T, bad map[string]bool) (*httptest.Server, *int) {
	t.Helper()
	files := map[string][]byte{}
	type file struct {
		P     string   `json:"p"`
		Size  int      `json:"size"`
		Sha   string   `json:"sha"`
		Names []string `json:"names"`
	}
	add := func(code, name string, names ...string) file {
		var gz bytes.Buffer
		w := gzip.NewWriter(&gz)
		w.Write([]byte("BDic" + code + name))
		w.Close()
		p := "spell/" + code + "/chromium/" + name + ".gz"
		b := gz.Bytes()
		sum := sha256.Sum256(b)
		if bad[code] {
			b = append([]byte{}, b...)
			b[len(b)-1] ^= 1 // the mirror serves other bytes than the catalogue names
		}
		files["/"+p] = b
		return file{P: p, Size: len(gz.Bytes()), Sha: hex.EncodeToString(sum[:]), Names: append([]string{name}, names...)}
	}
	cat := map[string]any{"version": 1, "languages": []any{
		map[string]any{"code": "es", "parts": map[string]any{"spell": map[string]any{"chromium": map[string]any{"lang": "es-ES", "files": []file{add("es", "es-ES-3-0.bdic")}}}}},
		map[string]any{"code": "de", "parts": map[string]any{"spell": map[string]any{"chromium": map[string]any{"lang": "de-DE", "files": []file{add("de", "de-DE-3-1.bdic", "de-DE-3-0.bdic")}}}}},
		map[string]any{"code": "pt", "parts": map[string]any{"spell": map[string]any{"chromium": map[string]any{"lang": "pt-BR", "files": []file{add("pt", "pt-BR-3-1.bdic")}}}}},
		map[string]any{"code": "ar", "parts": map[string]any{"spell": map[string]any{}}},
		// a catalogue entry that points outside its language is refused
		map[string]any{"code": "it", "parts": map[string]any{"spell": map[string]any{"chromium": map[string]any{"lang": "it-IT", "files": []file{{P: "spell/es/chromium/es-ES-3-0.bdic.gz", Size: 10, Sha: strings.Repeat("0", 64), Names: []string{"it-IT-3-0.bdic"}}}}}}},
	}}
	cb, _ := json.Marshal(cat)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/languages/index.json" {
			w.Write(cb)
			return
		}
		if b, ok := files[r.URL.Path]; ok {
			w.Write(b)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	old := dictsMirror
	dictsMirror = srv.URL + "/"
	t.Cleanup(func() { dictsMirror = old })
	return srv, &hits
}

func TestBrowserDictionariesFollowOrOSLanguages(t *testing.T) {
	_, hits := dictsServer(t, nil)
	home := t.TempDir()
	r := dictsSet(home, []string{"es", "de", "ar", "it", "../x", "pt"})
	if r["ok"] != true {
		t.Fatalf("set: %v", r)
	}
	if got := strings.Join(r["have"].([]string), ","); got != "de,es,pt" {
		t.Fatalf("have %s (ar has no Chromium dictionary, it's entry is refused)", got)
	}
	for _, n := range []string{"es-ES-3-0.bdic", "de-DE-3-1.bdic", "de-DE-3-0.bdic", "pt-BR-3-1.bdic"} {
		b, err := os.ReadFile(filepath.Join(dictsDir(home), n))
		if err != nil || !bytes.HasPrefix(b, []byte("BDic")) {
			t.Fatalf("%s: %v %q", n, err, b)
		}
	}
	// nothing missing: no network
	n := *hits
	if r := dictsSet(home, []string{"es", "de", "pt"}); r["ok"] != true || *hits != n {
		t.Fatalf("second set used the network: %v", r)
	}

	// the profile: files copied, languages added, other settings kept
	udd := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(udd, "Default"), 0o700))
	must(t, os.WriteFile(filepath.Join(udd, "Default", "Preferences"),
		[]byte(`{"browser":{"x":1},"spellcheck":{"dictionaries":["el","en-US"],"use_spelling_service":false}}`), 0o600))
	must(t, os.MkdirAll(filepath.Join(udd, "Dictionaries"), 0o700))
	must(t, os.WriteFile(filepath.Join(udd, "Dictionaries", "en-US-10-2.bdic"), []byte("BDic"), 0o644))
	must(t, dictsProfile(home, udd))
	for _, n := range []string{"es-ES-3-0.bdic", "de-DE-3-0.bdic", "pt-BR-3-1.bdic", "en-US-10-2.bdic"} {
		if _, err := os.Stat(filepath.Join(udd, "Dictionaries", n)); err != nil {
			t.Fatal(n, err)
		}
	}
	prefs := readPrefs(t, udd)
	if got := dictsList(prefs); got != "el,en-US,de,es,pt-BR" {
		t.Fatalf("dictionaries %s", got)
	}
	if prefs["browser"].(map[string]any)["x"] != 1.0 || prefs["spellcheck"].(map[string]any)["use_spelling_service"] != false {
		t.Fatalf("other settings changed: %v", prefs)
	}

	// German taken off in orOS: its files go here and from the profile, Greek and English stay
	if r := dictsSet(home, []string{"es", "pt"}); r["ok"] != true {
		t.Fatal(r)
	}
	if _, err := os.Stat(filepath.Join(dictsDir(home), "de-DE-3-1.bdic")); !os.IsNotExist(err) {
		t.Fatal("German file kept")
	}
	must(t, dictsProfile(home, udd))
	if got := dictsList(readPrefs(t, udd)); got != "el,en-US,es,pt-BR" {
		t.Fatalf("after removal %s", got)
	}
	if _, err := os.Stat(filepath.Join(udd, "Dictionaries", "de-DE-3-0.bdic")); !os.IsNotExist(err) {
		t.Fatal("German left in the profile")
	}
	if _, err := os.Stat(filepath.Join(udd, "Dictionaries", "en-US-10-2.bdic")); err != nil {
		t.Fatal("the image's English dictionary was removed")
	}
	// added again
	if r := dictsSet(home, []string{"es", "pt", "de"}); r["ok"] != true {
		t.Fatal(r)
	}
	must(t, dictsProfile(home, udd))
	if got := dictsList(readPrefs(t, udd)); got != "el,en-US,es,pt-BR,de" {
		t.Fatalf("added again %s", got)
	}

	// a new profile without Preferences gets one with the list
	udd2 := t.TempDir()
	must(t, dictsProfile(home, udd2))
	if got := dictsList(readPrefs(t, udd2)); got != "de,es,pt-BR" {
		t.Fatalf("new profile %s", got)
	}
	// Preferences that are not JSON are left alone
	udd3 := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(udd3, "Default"), 0o700))
	must(t, os.WriteFile(filepath.Join(udd3, "Default", "Preferences"), []byte("{broken"), 0o600))
	if dictsProfile(home, udd3) == nil {
		t.Fatal("broken Preferences rewritten")
	}
	if b, _ := os.ReadFile(filepath.Join(udd3, "Default", "Preferences")); string(b) != "{broken" {
		t.Fatal("broken Preferences changed")
	}
}

func TestBrowserDictionaryWithTheWrongHashIsNeverKept(t *testing.T) {
	dictsServer(t, map[string]bool{"es": true})
	home := t.TempDir()
	r := dictsSet(home, []string{"es", "de"})
	if r["ok"] != false || strings.Join(r["failed"].([]string), ",") != "es" {
		t.Fatalf("%v", r)
	}
	if _, err := os.Stat(filepath.Join(dictsDir(home), "es-ES-3-0.bdic")); !os.IsNotExist(err) {
		t.Fatal("a file with the wrong SHA-256 was kept")
	}
	ents, _ := os.ReadDir(dictsDir(home))
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatal("temporary file left", e.Name())
		}
	}
	if _, err := os.Stat(filepath.Join(dictsDir(home), "de-DE-3-1.bdic")); err != nil {
		t.Fatal("one bad file stopped the others")
	}
}

func readPrefs(t *testing.T, udd string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(udd, "Default", "Preferences"))
	must(t, err)
	var p map[string]any
	must(t, json.Unmarshal(b, &p))
	return p
}

func dictsList(p map[string]any) string {
	var out []string
	for _, v := range p["spellcheck"].(map[string]any)["dictionaries"].([]any) {
		out = append(out, v.(string))
	}
	return strings.Join(out, ",")
}

func TestBrowserStartPutsTheDictionariesIn(t *testing.T) {
	b, err := os.ReadFile("../config/includes.chroot/etc/chromium.d/zz-oros")
	must(t, err)
	if !strings.Contains(string(b), `/opt/oros/oros-system dicts --profile "$oros_udd"`) {
		t.Fatal("zz-oros does not run dicts --profile")
	}
	ext, err := os.ReadFile("extension/content.js")
	must(t, err)
	for _, want := range []string{`cmd: "dicts.set"`, `"oros-langs-changed"`, `localStorage.getItem("oros-langs")`} {
		if !strings.Contains(string(ext), want) {
			t.Fatal("extension lacks", want)
		}
	}
}
