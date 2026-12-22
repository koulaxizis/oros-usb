package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The repository's tools: each has a licence, a guide, a way in on both
// platforms where we offer it, and every app that calls it by name.
func TestRepoTools(t *testing.T) {
	c := repoCatalog(t)
	n := 0
	for _, it := range c.Items {
		if it.Kind != "tool" {
			continue
		}
		n++
		if it.Category != "tools" {
			t.Errorf("%s: tools sit on the tools shelf", it.ID)
		}
		if it.Guide != "tool-"+it.ID {
			t.Errorf("%s: guide %q", it.ID, it.Guide)
		}
		// Ghostscript: winget-pkgs has no package any more (2026-12-21);
		// orOS Bridge still finds one installed from ghostscript.com.
		if it.Install.Windows == nil && it.ID != "ghostscript" && !it.Extra {
			t.Errorf("%s: no way in on Windows", it.ID)
		}
		if len(it.UsedBy) == 0 && !it.Extra {
			t.Errorf("%s: no orOS app calls it", it.ID)
		}
		if it.Extra && len(it.Oros) == 0 {
			t.Errorf("%s: an extra names the orOS apps that do the job first", it.ID)
		}
		for _, u := range it.UsedBy {
			for _, lang := range []string{"en", "el", "de"} {
				if u.Name[lang] == "" {
					t.Errorf("%s: app %s has no %s name", it.ID, u.App, lang)
				}
			}
		}
		// Not in the catalog: yt-dlp (study 12-21: the video sites' terms).
		if it.ID == "yt-dlp" {
			t.Error("yt-dlp stays out")
		}
	}
	if n < 8 {
		t.Errorf("only %d tools", n)
	}
	for _, id := range []string{"libreoffice", "kiwix-desktop", "comfyui",
		// PRF-8+9 (profiles study, Chris 2026-12-21): extras only for a gap.
		"darktable", "displaycal", "obs-studio", "fontforge", "freecad", "prusaslicer", "kicad",
		"vscodium", "retroarch", "prism-launcher", "qgis", "nvda", "veracrypt"} {
		if it, ok := c.item(id, "tool"); !ok || !it.Extra {
			t.Errorf("extra %s missing", id)
		}
	}
	for _, id := range []string{"ghostscript", "ffmpeg", "blender", "tesseract"} {
		if _, ok := c.item(id, "tool"); !ok {
			t.Errorf("tool %s missing", id)
		}
	}
}

func TestToolEntriesRefused(t *testing.T) {
	const head = `{"version":1,"items":[{"id":"gs","kind":"tool","category":"tools","name":{"en":"x"},"licence":"MIT",`
	bad := []string{
		head + `"install":{}}]}`,
		head + `"install":{"linux":{"via":"apt","ref":"gs"}}}]}`,
		head + `"install":{"linux":{"via":"image","bin":"../gs"}}}]}`,
		head + `"install":{"linux":{"via":"image","bin":"usr/bin/gs"}}}]}`,
		head + `"install":{"linux":{"via":"winget","ref":"A.B"}}}]}`,
		head + `"install":{"windows":{"via":"image","bin":"gs"}}}]}`,
		head + `"install":{"windows":{"via":"winget","ref":"A.B; calc"}}}]}`,
		head + `"install":{"linux":{"via":"archive","ref":"jgm/pandoc","bin":"bin/pandoc"}}}]}`,
		head + `"install":{"linux":{"via":"archive","ref":"jgm/pandoc","asset":"x","bin":"../pandoc"}}}]}`,
		head + `"install":{"linux":{"via":"archive","ref":"jgm/pandoc","asset":"(","bin":"pandoc"}}}]}`,
		head + `"install":{"linux":{"via":"image","bin":"gs"}},"guide":"../x"}]}`,
		head + `"install":{"linux":{"via":"image","bin":"gs"}},"usedBy":[{"app":"files","action":"rm -rf","name":{"en":"x"}}]}]}`,
		head + `"install":{"linux":{"via":"image","bin":"gs"}},"usedBy":[{"app":"files","action":"pdf"}]}]}`,
		`{"version":1,"items":[{"id":"gs","kind":"tool","category":"tools","name":{"en":"x"},"install":{"linux":{"via":"image","bin":"gs"}}}]}`,
		`{"version":1,"items":[{"id":"GS","kind":"tool","category":"tools","name":{"en":"x"},"licence":"MIT","install":{"linux":{"via":"image","bin":"gs"}}}]}`,
	}
	for _, b := range bad {
		if _, err := parseCatalog([]byte(b)); err == nil {
			t.Errorf("accepted %s", b)
		}
	}
	good := head + `"install":{"linux":{"via":"image","bin":"gs"},"windows":{"via":"winget","ref":"ArtifexSoftware.GhostScript"}},"guide":"tool-gs","usedBy":[{"app":"files","action":"pdf-compress","name":{"en":"Files"}}]}]}`
	if _, err := parseCatalog([]byte(good)); err != nil {
		t.Errorf("refused a good entry: %v", err)
	}
}

func testZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, body)
	}
	z.Close()
	return b.Bytes()
}

// An archive tool comes only from its own repository's release, only with
// the pinned SHA-256, into the home folder, and leaves with Remove.
func TestArchiveToolInstallsChecksAndLeaves(t *testing.T) {
	home := t.TempDir()
	payload := testZip(t, map[string]string{"esr/realesrgan-ncnn-vulkan": "#!/bin/sh\n", "esr/models/x.bin": "m"})
	oldGet, oldPins := toolGet, toolsPinFile
	defer func() { toolGet, toolsPinFile = oldGet, oldPins }()
	var asked []string
	toolGet = func(u string, max int64, out io.Writer, step func(n, total int64)) error {
		asked = append(asked, u)
		_, err := out.Write(payload)
		return err
	}
	it := catItem{ID: "realesrgan", Kind: "tool", Install: &catInstall{Linux: &catVia{Via: "archive", Ref: "xinntao/Real-ESRGAN",
		Asset: `^realesrgan-ncnn-vulkan-[0-9]+-ubuntu\.zip$`, Bin: "realesrgan-ncnn-vulkan"}}}
	good := toolPin{Version: "v0.2.5.0", URL: "https://github.com/xinntao/Real-ESRGAN/releases/download/v0.2.5.0/realesrgan-ncnn-vulkan-20220424-ubuntu.zip", SHA256: sha(payload)}
	writePins := func(p toolPin) {
		toolsPinFile = filepath.Join(t.TempDir(), "tools.json")
		b, _ := json.Marshal(map[string]toolPin{"realesrgan": p})
		os.WriteFile(toolsPinFile, b, 0o644)
	}
	noop := func(string, int) {}

	// not the catalog's repository, not the allowed file, a wrong checksum
	for _, p := range []toolPin{
		{URL: "https://github.com/evil/Real-ESRGAN/releases/download/v1/realesrgan-ncnn-vulkan-20220424-ubuntu.zip", SHA256: good.SHA256},
		{URL: "https://github.com/xinntao/Real-ESRGAN/releases/download/v1/other.zip", SHA256: good.SHA256},
		{URL: "http://github.com/xinntao/Real-ESRGAN/releases/download/v1/realesrgan-ncnn-vulkan-20220424-ubuntu.zip", SHA256: good.SHA256},
	} {
		writePins(p)
		if err := toolRun(home, "install", it, noop); err == nil {
			t.Errorf("installed from %s", p.URL)
		}
	}
	if len(asked) != 0 {
		t.Fatalf("downloaded %v", asked)
	}
	bad := good
	bad.SHA256 = strings.Repeat("0", 64)
	writePins(bad)
	if err := toolRun(home, "install", it, noop); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("a wrong checksum: %v", err)
	}
	if _, err := os.Stat(toolDir(home, "realesrgan")); err == nil {
		t.Fatal("kept a download with the wrong checksum")
	}

	writePins(good)
	if err := toolRun(home, "install", it, noop); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(toolDir(home, "realesrgan"), "realesrgan-ncnn-vulkan")
	if fi, err := os.Stat(bin); err != nil || fi.Mode()&0o111 == 0 {
		t.Fatalf("program not there or not runnable: %v", err)
	}
	pins, _ := readToolPins()
	if ok, v, old := toolState(home, it, nil, pins); !ok || v != "v0.2.5.0" || old {
		t.Fatalf("state %v %q %v", ok, v, old)
	}
	// a newer system pins another file: the tool is out of date, update brings it
	newer := good
	newer.Version, newer.SHA256 = "v0.3.0", sha(payload)
	payload = testZip(t, map[string]string{"realesrgan-ncnn-vulkan": "#!/bin/sh\necho 2\n"})
	newer.SHA256 = sha(payload)
	writePins(newer)
	pins, _ = readToolPins()
	if _, _, old := toolState(home, it, nil, pins); !old {
		t.Fatal("not out of date after a new pin")
	}
	c := catalog{Version: 1, Items: []catItem{it}}
	if err := toolUpdates(home, c, noop); err != nil {
		t.Fatal(err)
	}
	if ok, v, old := toolState(home, it, nil, pins); !ok || v != "v0.3.0" || old {
		t.Fatalf("after update %v %q %v", ok, v, old)
	}
	if err := toolRun(home, "remove", it, noop); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := toolState(home, it, nil, pins); ok {
		t.Fatal("still there after Remove")
	}
}

func TestZipOutsideTheFolderIsRefused(t *testing.T) {
	dst := t.TempDir()
	zp := filepath.Join(t.TempDir(), "x.zip")
	os.WriteFile(zp, testZip(t, map[string]string{"a/../../evil": "x"}), 0o644)
	if err := unzipStrip(zp, dst, 0); err == nil {
		t.Fatal("unpacked a name that leaves the folder")
	}
}

// A tool the image carries cannot be installed or removed through the
// center; a Windows-only one is not listed here.
func TestImageToolsAreNotInstalled(t *testing.T) {
	it := catItem{ID: "ghostscript", Kind: "tool", Install: &catInstall{Linux: &catVia{Via: "image", Bin: "sh"}}}
	if err := toolRun(t.TempDir(), "install", it, func(string, int) {}); err == nil {
		t.Fatal("installed a tool of the image")
	}
	if ok, _, _ := toolState(t.TempDir(), it, nil, nil); !ok {
		t.Fatal("sh is in the PATH")
	}
	win := catItem{ID: "x", Kind: "tool", Install: &catInstall{Windows: &catVia{Via: "winget", Ref: "A.B"}}}
	if linuxVia(win) != nil {
		t.Fatal("a Windows-only tool offered here")
	}
}
