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

// BOOT-DISK (beta.18 laptop, 2026-12-23): started from slot A/B with the
// squashfs in RAM, the medium is tmpfs; the disk is the one with orOS's
// own partitions, and its EFI partition is found in lsblk's flat list.
func TestStartDiskFromOrOSPartitions(t *testing.T) {
	const laptop = `{"blockdevices":[
{"name":"loop0","pkname":null,"type":"loop","fstype":"squashfs","label":null},
{"name":"sda","pkname":null,"type":"disk","fstype":null,"label":null},
{"name":"sda1","pkname":"sda","type":"part","fstype":"vfat","label":"OROS"},
{"name":"sda2","pkname":"sda","type":"part","fstype":"ext4","label":"orossys"},
{"name":"sda3","pkname":"sda","type":"part","fstype":"crypto_LUKS","label":"oros-orosdisk"},
{"name":"oros-data","pkname":"sda3","type":"crypt","fstype":"ext4","label":"orosdisk"},
{"name":"sdb","pkname":null,"type":"disk","fstype":null,"label":null},
{"name":"sdb1","pkname":"sdb","type":"part","fstype":"vfat","label":"OROS"}]}`
	if got := bootDiskFrom(laptop); got != "sda" {
		t.Fatalf("laptop: got %q, want sda", got)
	}
	// no system slots: the data partition, also inside an opened LUKS
	const stick = `{"blockdevices":[
{"name":"sdc","pkname":null,"type":"disk"},
{"name":"sdc3","pkname":"sdc","type":"part","fstype":"crypto_LUKS","label":"oros-persistence"},
{"name":"oros-data","pkname":"sdc3","type":"crypt","fstype":"ext4","label":"persistence"}]}`
	if got := bootDiskFrom(stick); got != "sdc" {
		t.Errorf("stick: got %q, want sdc", got)
	}
	// two orOS disks: no guess
	const two = `{"blockdevices":[
{"name":"sda","type":"disk"},{"name":"sda2","pkname":"sda","type":"part","fstype":"ext4","label":"orossys"},
{"name":"sdb","type":"disk"},{"name":"sdb2","pkname":"sdb","type":"part","fstype":"ext4","label":"orossys"}]}`
	if got := bootDiskFrom(two); got != "" {
		t.Errorf("two orOS disks gave %q", got)
	}
	if got := bootDiskFrom(`{"blockdevices":[]}`); got != "" {
		t.Errorf("nothing gave %q", got)
	}
	// and the laptop's EFI partition, from the same flat list
	const esp = `{"blockdevices":[
{"name":"sda","path":"/dev/sda","fstype":null,"label":null,"parttype":null,"pkname":null},
{"name":"sda1","path":"/dev/sda1","fstype":"vfat","label":"OROS","parttype":"c12a7328-f81f-11d2-ba4b-00a0c93ec93b","pkname":"sda"},
{"name":"sdb1","path":"/dev/sdb1","fstype":"vfat","label":"OROS","parttype":"0xef","pkname":"sdb"}]}`
	if got, err := pickESP(esp, bootDiskFrom(laptop)); err != nil || got != "/dev/sda1" {
		t.Errorf("laptop ESP: got %q %v", got, err)
	}
}
