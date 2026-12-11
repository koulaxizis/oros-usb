package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReaperLinkFromThePage(t *testing.T) {
	page := `<a href="files/7.x/reaper755_linux_aarch64.tar.xz">arm</a>
<a href="files/7.x/reaper755_linux_x86_64.tar.xz">x86_64</a>`
	u, v, err := reaperLink(page)
	if err != nil || u != "https://www.reaper.fm/files/7.x/reaper755_linux_x86_64.tar.xz" || v != "7.55" {
		t.Fatalf("%q %q %v", u, v, err)
	}
	u, v, err = reaperLink(`href="https://www.reaper.fm/files/8.x/reaper801_linux_x86_64.tar.xz"`)
	if err != nil || v != "8.01" || !strings.HasPrefix(u, "https://www.reaper.fm/files/8.x/") {
		t.Fatalf("%q %q %v", u, v, err)
	}
	for _, bad := range []string{"", `files/7.x/reaper755_x64-install.exe`, `files/7.x/reaper655_linux_x86_64.tar.xz`} {
		if _, _, err := reaperLink(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

// nullZip makes a release zip like NULL-JSFX-JSFX.zip, with a file that
// tries to leave its folder.
func nullZip(t *testing.T, extra string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range map[string]string{
		"NULL-JSFX-JSFX/null_jsfx/air.jsfx":                "desc:air " + extra,
		"NULL-JSFX-JSFX/null_jsfx/gfx/null_gfx.jsfx-inc":   "inc",
		"NULL-JSFX-JSFX/FXChains/NULL JSFX/Vocal.RfxChain": "chain",
		"NULL-JSFX-JSFX/fonts/NotoSans-Regular.ttf":        "font",
		"NULL-JSFX-JSFX/INSTALL.txt":                       "not copied",
		"NULL-JSFX-JSFX/Remote/reaper_www_root/x.html":     "not copied",
		"NULL-JSFX-JSFX/null_jsfx/../../../../escape.jsfx": "bad",
		"NULL-JSFX-JSFX/null_jsfx/" + extra + ".jsfx":      "only in this release",
	} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	z.Close()
	return b.Bytes()
}

func TestNullJSFXGoesIntoREAPER(t *testing.T) {
	home := t.TempDir()
	zp := filepath.Join(t.TempDir(), "j.zip")
	os.WriteFile(zp, nullZip(t, "one"), 0o644)
	if err := unpackNullJSFX(home, zp); err != nil {
		t.Fatal(err)
	}
	res := reaperResource(home)
	for _, p := range []string{"Effects/null_jsfx/air.jsfx", "Effects/null_jsfx/gfx/null_gfx.jsfx-inc", "Effects/null_jsfx/one.jsfx", "FXChains/NULL JSFX/Vocal.RfxChain"} {
		if _, err := os.Stat(filepath.Join(res, p)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".local/share/fonts/NULL JSFX/NotoSans-Regular.ttf")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(res, "INSTALL.txt"), filepath.Join(res, "Remote"), filepath.Join(home, "escape.jsfx"), filepath.Join(res, "escape.jsfx")} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("%s was written", p)
		}
	}
	// the person's own effects stay; an update replaces null_jsfx whole
	os.WriteFile(filepath.Join(res, "Effects", "mine.jsfx"), []byte("x"), 0o644)
	os.WriteFile(zp, nullZip(t, "two"), 0o644)
	if err := unpackNullJSFX(home, zp); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(res, "Effects/null_jsfx/one.jsfx")); err == nil {
		t.Fatal("old release's file left in null_jsfx")
	}
	if _, err := os.Stat(filepath.Join(res, "Effects/mine.jsfx")); err != nil {
		t.Fatal("the person's effect was removed")
	}
}

func TestReaperFetchEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("xz"); err != nil {
		t.Skip("no xz")
	}
	home := t.TempDir()
	// a tarball shaped like REAPER's
	src := t.TempDir()
	top := filepath.Join(src, "reaper_linux_x86_64")
	os.MkdirAll(filepath.Join(top, "REAPER"), 0o755)
	os.WriteFile(filepath.Join(top, "REAPER", "reaper"), []byte("#!/bin/sh\n"), 0o755)
	os.WriteFile(filepath.Join(top, "install-reaper.sh"), []byte("#!/bin/sh\n"), 0o755)
	tarball := filepath.Join(t.TempDir(), "r.tar.xz")
	if out, err := exec.Command("tar", "-cJf", tarball, "-C", src, "reaper_linux_x86_64").CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	tb, _ := os.ReadFile(tarball)
	zb := nullZip(t, "one")
	sum := sha256.Sum256(zb)
	api := fmt.Sprintf(`{"tag_name":"4.2.2","assets":[{"name":"NULL-JSFX-JSFX.zip","browser_download_url":"https://github.com/koulaxizis/null-jsfx/releases/download/4.2.2/NULL-JSFX-JSFX.zip","digest":"sha256:%s"}]}`, hex.EncodeToString(sum[:]))
	files := map[string][]byte{
		reaperPage: []byte(`<a href="files/7.x/reaper755_linux_x86_64.tar.xz">`),
		"https://www.reaper.fm/files/7.x/reaper755_linux_x86_64.tar.xz": []byte(tb),
		nullJSFXAPI: []byte(api),
		"https://github.com/koulaxizis/null-jsfx/releases/download/4.2.2/NULL-JSFX-JSFX.zip": zb,
	}
	old, oldNull := reaperGet, nullGet
	defer func() { reaperGet, nullGet = old, oldNull }()
	reaperGet = func(u string, max int64, out io.Writer, step func(n, total int64)) error {
		b, ok := files[u]
		if !ok {
			return fmt.Errorf("unexpected %s", u)
		}
		_, err := out.Write(b)
		return err
	}
	nullGet = reaperGet
	if err := reaperFetch(home, func(string, int) {}); err != nil {
		t.Fatal(err)
	}
	a, ok := reaperInstalled(home)
	if !ok || a.Version != "7.55" || a.NullJSFX != "4.2.2" {
		t.Fatalf("%+v %v", a, ok)
	}
	if _, err := os.Stat(filepath.Join(reaperDir(home), "install-reaper.sh")); err == nil {
		t.Fatal("installer script kept")
	}
	if _, err := os.Stat(filepath.Join(reaperResource(home), "Effects/null_jsfx/air.jsfx")); err != nil {
		t.Fatal(err)
	}
	// a wrong checksum keeps REAPER and says so
	files["https://github.com/koulaxizis/null-jsfx/releases/download/4.2.2/NULL-JSFX-JSFX.zip"] = nullZip(t, "evil")
	err := reaperFetch(home, func(string, int) {})
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("wrong checksum: %v", err)
	}
	if _, ok := reaperInstalled(home); !ok {
		t.Fatal("REAPER gone after a NULL JSFX error")
	}
	// a download address elsewhere is refused
	files[nullJSFXAPI] = []byte(strings.Replace(api, "https://github.com/koulaxizis/null-jsfx/", "https://evil.example/", 1))
	files["https://evil.example/releases/download/4.2.2/NULL-JSFX-JSFX.zip"] = zb
	if err := reaperFetch(home, func(string, int) {}); err == nil || !strings.Contains(err.Error(), "unexpected address") {
		t.Fatalf("other host: %v", err)
	}
}
