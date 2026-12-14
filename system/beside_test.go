package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// K8: orOS's partitions go into the largest free area of a Windows-like
// GPT disk; every partition that was there stays exactly as it was.
func TestBesideUsesOnlyFreeSpace(t *testing.T) {
	if _, err := exec.LookPath("sfdisk"); err != nil {
		t.Skip("no sfdisk")
	}
	img := filepath.Join(t.TempDir(), "disk.img")
	f, _ := os.Create(img)
	f.Truncate(60 << 30)
	f.Close()
	cmd := exec.Command("sfdisk", "-q", img)
	cmd.Stdin = strings.NewReader(`label: gpt
size=100MiB, type=U, name="EFI system partition"
size=16MiB, type=E3C9E316-0B5C-4DB8-817D-F92DF00215AE
size=10GiB, type=EBD0A0A2-B9E5-4433-87C0-68B6B72699C7, name="Basic data partition"
start=50GiB, size=1GiB, type=DE94BBA4-06D1-4D40-A16A-BFD50179D6AC
`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	free, win := besideSpace(img)
	if !win || free < 42e9 || free > 44e9 {
		t.Fatal(free, win)
	}
	before, _ := readTable(img)
	parts, esp, err := besidePartitions(img, 4096, false)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := readTable(img)
	if len(after.Partitions) != len(before.Partitions)+2 || esp != 5 || len(parts) != 2 {
		t.Fatal(after.Partitions, esp, parts)
	}
	for i, p := range before.Partitions {
		if after.Partitions[i] != p {
			t.Fatal("changed:", p, after.Partitions[i])
		}
	}
	// The new ones lie between the Windows partition and the recovery one.
	if parts[0][0] < 10<<21 || parts[1][0]+parts[1][1] > 50<<21 {
		t.Fatal(parts)
	}
	// A second run finds too little room and changes nothing.
	if _, _, err := besidePartitions(img, 4096, false); err == nil || !strings.Contains(err.Error(), "free space") {
		t.Fatal(err)
	}
	again, _ := readTable(img)
	if len(again.Partitions) != len(after.Partitions) {
		t.Fatal("a refused run changed the table")
	}
}

func TestBesideNeedsGPT(t *testing.T) {
	if _, err := exec.LookPath("sfdisk"); err != nil {
		t.Skip("no sfdisk")
	}
	img := filepath.Join(t.TempDir(), "mbr.img")
	f, _ := os.Create(img)
	f.Truncate(40 << 30)
	f.Close()
	cmd := exec.Command("sfdisk", "-q", img)
	cmd.Stdin = strings.NewReader("label: dos\nsize=10GiB, type=7\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	if _, _, err := besidePartitions(img, 4096, false); err == nil || !strings.Contains(err.Error(), "GPT") {
		t.Fatal(err)
	}
	if free, _ := besideSpace(img); free != 0 {
		t.Fatal(free)
	}
}

func TestWindowsMenuAddedOnce(t *testing.T) {
	esp := t.TempDir()
	writeFile(t, filepath.Join(esp, "boot/grub/grub.cfg"), "menuentry \"orOS\" {}\n")
	for i := 0; i < 2; i++ {
		if err := addWindowsMenu(esp); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(esp, "boot/grub/grub.cfg"))
	if strings.Count(string(b), `menuentry "Windows"`) != 1 || !strings.HasPrefix(string(b), "menuentry \"orOS\"") {
		t.Fatal(string(b))
	}
	if partNumber("nvme0n1p5") != 5 || partNumber("disk.img12") != 12 {
		t.Fatal("partNumber")
	}
}
