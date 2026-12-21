package main

import "testing"

// TestEFIPartitionOfTheStartDiskOnly: the ESP fwupd gets is the FAT "OROS"
// (or the EFI type) of the disk orOS started from, never another disk's
// (ESP-FW, live test 2026-12-21).
func TestEFIPartitionOfTheStartDiskOnly(t *testing.T) {
	const l = `{"blockdevices":[
	 {"name":"nvme0n1p1","path":"/dev/nvme0n1p1","fstype":"vfat","label":"SYSTEM","parttype":"c12a7328-f81f-11d2-ba4b-00a0c93ec93b","pkname":"nvme0n1"},
	 {"name":"sda1","path":"/dev/sda1","fstype":"iso9660","label":"OROS","parttype":"0x0","pkname":"sda"},
	 {"name":"sda2","path":"/dev/sda2","fstype":"vfat","label":null,"parttype":"0xef","pkname":"sda"},
	 {"name":"sda3","path":"/dev/sda3","fstype":"vfat","label":"OROS","parttype":"0xc","pkname":"sda"},
	 {"name":"sdb1","path":"/dev/sdb1","fstype":"vfat","label":"OROS","parttype":"0xc","pkname":"sdb"}]}`
	for disk, want := range map[string]string{"sda": "/dev/sda3", "nvme0n1": "/dev/nvme0n1p1", "sdb": "/dev/sdb1"} {
		if got, err := pickESP(l, disk); err != nil || got != want {
			t.Errorf("%s: got %q %v, want %s", disk, got, err, want)
		}
	}
	if got, err := pickESP(l, ""); err == nil {
		t.Errorf("no start disk gave %q", got)
	}
	if got, err := pickESP(l, "sdc"); err == nil {
		t.Errorf("another disk gave %q", got)
	}
	// the type alone, when no partition is labelled OROS
	const typed = `{"blockdevices":[{"name":"sda2","path":"/dev/sda2","fstype":"vfat","label":"EFI","parttype":"0xef","pkname":"sda"}]}`
	if got, _ := pickESP(typed, "sda"); got != "/dev/sda2" {
		t.Errorf("by type: %q", got)
	}
}
