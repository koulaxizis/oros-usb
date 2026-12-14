package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLayerBranches(t *testing.T) {
	meta := `[Application]
name=com.valvesoftware.Steam
runtime=org.freedesktop.Platform/x86_64/24.08

[Extension org.freedesktop.Platform.Compat.i386]
version=24.08

[Extension org.freedesktop.Platform.VulkanLayer]
directory=share/vulkan/implicit_layer.d
versions=24.08;23.08;bad;../x
merge-dirs=vulkan/implicit_layer.d

[Extension com.valvesoftware.Steam.CompatibilityTool]
version=stable
`
	if got := layerBranches(meta); !reflect.DeepEqual(got, []string{"24.08", "23.08"}) {
		t.Fatal(got)
	}
	if got := layerBranches("[Extension org.freedesktop.Platform.VulkanLayer]\nversion=25.08\n"); !reflect.DeepEqual(got, []string{"25.08"}) {
		t.Fatal(got)
	}
	if got := layerBranches("[Application]\nname=x\n"); got != nil {
		t.Fatal(got)
	}
}

// TestGameTools: the layers each installed game app asks for, once per
// branch; the overlay is read back from flatpak's own override file.
func TestGameTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	oldMeta, oldRt := appMetadata, installedRuntimes
	defer func() { appMetadata, installedRuntimes = oldMeta, oldRt }()
	appMetadata = func(id string) (string, error) {
		v := "24.08"
		if id == "net.lutris.Lutris" {
			v = "25.08;24.08"
		}
		return "[Extension org.freedesktop.Platform.VulkanLayer]\nversions=" + v + "\n", nil
	}
	installedRuntimes = func() map[string]bool {
		return map[string]bool{"org.freedesktop.Platform.VulkanLayer.MangoHud//24.08": true}
	}
	c := catalog{Items: []catItem{
		{ID: "com.valvesoftware.Steam", Kind: "flatpak", Section: "games"},
		{ID: "net.lutris.Lutris", Kind: "flatpak", Section: "games"},
		{ID: "io.itch.itch", Kind: "flatpak", Section: "games"},
		{ID: "ch.protonmail.protonmail-bridge", Kind: "flatpak", Section: "apps"},
	}}
	apps := gameApps(c, map[string]string{"com.valvesoftware.Steam": "", "net.lutris.Lutris": "", "ch.protonmail.protonmail-bridge": ""})
	if !reflect.DeepEqual(apps, []string{"com.valvesoftware.Steam", "net.lutris.Lutris"}) {
		t.Fatal(apps)
	}
	want, missing := gameLayerRefs(apps)
	if len(want) != 4 {
		t.Fatalf("want %v", want)
	}
	if !reflect.DeepEqual(missing, []string{
		"org.freedesktop.Platform.VulkanLayer.MangoHud//25.08",
		"org.freedesktop.Platform.VulkanLayer.gamescope//24.08",
		"org.freedesktop.Platform.VulkanLayer.gamescope//25.08",
	}) {
		t.Fatalf("missing %v", missing)
	}

	f := overridesFile(home, "com.valvesoftware.Steam")
	if overlayOn(home, "com.valvesoftware.Steam") {
		t.Fatal("on without a file")
	}
	_ = os.MkdirAll(filepath.Dir(f), 0o755)
	_ = os.WriteFile(f, []byte("[Context]\nfilesystems=/media\n\n[Environment]\nMANGOHUD=1\n"), 0o644)
	if !overlayOn(home, "com.valvesoftware.Steam") {
		t.Fatal("not on")
	}
	_ = os.WriteFile(f, []byte("[Context]\nMANGOHUD=1\n"), 0o644)
	if overlayOn(home, "com.valvesoftware.Steam") {
		t.Fatal("on from another group")
	}
}
