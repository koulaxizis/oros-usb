package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The config.cfg of a disk installed before NVIDIA's driver came (wave G5):
// it loads boot.cfg but never gpu.cfg.
const preG5Config = `set default=0
set timeout_style=hidden
set timeout=2

if regexp --set=1:orosdev '^\(?([^,)]+)' "$root"; then
	search --no-floppy --file --set=orosupd --hint="${orosdev}," /oros-system/boot.cfg
else
	search --no-floppy --file --set=orosupd /oros-system/boot.cfg
fi
if [ -n "$orosupd" ]; then
	source ($orosupd)/oros-system/boot.cfg
fi
`

func TestMendGrubConfigAddsGpuCfg(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.cfg")
	_ = os.WriteFile(p, []byte(preG5Config), 0o644)
	changed, err := mendGrubConfig(p)
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	gpu := strings.Index(s, "source ($orosgpu)/oros-system/gpu.cfg")
	upd := strings.Index(s, "source ($orosupd)/oros-system/boot.cfg")
	if gpu < 0 || upd < 0 || gpu > upd {
		t.Fatalf("gpu.cfg must be read before boot.cfg:\n%s", s)
	}
	if !strings.Contains(s, "gpu.try") || !strings.HasPrefix(s, "set default=0\n") {
		t.Fatalf("%s", s)
	}
	if changed, err := mendGrubConfig(p); changed || err != nil {
		t.Fatal("mended twice", err)
	}
}

// The block is the one build.sh writes, so both menus behave alike.
func TestEspGpuBlockMatchesBuildSh(t *testing.T) {
	b, err := os.ReadFile("../scripts/build.sh")
	if err != nil {
		t.Skip(err)
	}
	for _, l := range strings.Split(espGpuBlock, "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if !strings.Contains(string(b), l+"\n") {
			t.Fatalf("not in build.sh: %q", l)
		}
	}
}

func TestMendGrubConfigLeavesOtherFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.cfg")
	_ = os.WriteFile(p, []byte("set default=0\n"), 0o644)
	if changed, err := mendGrubConfig(p); changed || err == nil {
		t.Fatal("changed a config that is not orOS's", changed, err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "set default=0\n" {
		t.Fatal("file changed")
	}
}
