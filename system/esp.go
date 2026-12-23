package main

// ESP-FW (live test 2026-12-21): fwupd said "UEFI ESP partition not
// detected", so no UEFI firmware (BIOS) update could ever be offered: the
// image has no udisks and mounts no EFI partition. At every start
// oros-esp.service runs "oros-system esp --mount" (as root): the FAT
// partition "OROS" (or the EFI type) of the disk orOS started from goes
// to /boot/efi, where /etc/fwupd/fwupd.conf (EspLocation) looks. Only
// that disk's partition, never another computer's or stick's. On a stick
// firmware.go still keeps UEFI updates for an installed orOS.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const espMount = "/boot/efi"

// espTypes are the EFI system partition's type on GPT and MBR.
var espTypes = map[string]bool{"c12a7328-f81f-11d2-ba4b-00a0c93ec93b": true, "0xef": true}

// pickESP finds disk's EFI partition in lsblk -J -l -o NAME,PATH,FSTYPE,LABEL,PARTTYPE,PKNAME.
func pickESP(lsblkJSON, disk string) (string, error) {
	var l struct {
		Blockdevices []struct {
			Name     string  `json:"name"`
			Path     string  `json:"path"`
			FSType   *string `json:"fstype"`
			Label    *string `json:"label"`
			PartType *string `json:"parttype"`
			PKName   *string `json:"pkname"`
		} `json:"blockdevices"`
	}
	if err := json.Unmarshal([]byte(lsblkJSON), &l); err != nil {
		return "", err
	}
	s := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.ToLower(strings.TrimSpace(*p))
	}
	byType := ""
	for _, b := range l.Blockdevices {
		if disk == "" || s(b.PKName) != strings.ToLower(disk) || s(b.FSType) != "vfat" {
			continue
		}
		if strings.EqualFold(s(b.Label), espLabel) {
			return b.Path, nil
		}
		if espTypes[s(b.PartType)] && byType == "" {
			byType = b.Path
		}
	}
	if byType != "" {
		return byType, nil
	}
	return "", errors.New("no EFI partition on " + disk)
}

func espMain(args []string) int {
	if len(args) != 1 || args[0] != "--mount" {
		fmt.Fprintln(os.Stderr, "usage: oros-system esp --mount")
		return 2
	}
	if out, err := run("findmnt", "-n", espMount); err == nil && strings.TrimSpace(out) != "" {
		return 0 // already there
	}
	disk := bootDisk()
	if disk == "" {
		// an ISO written to the whole stick: the medium is the disk itself
		if src, err := run("findmnt", "-n", "-o", "SOURCE", liveDir); err == nil && strings.HasPrefix(strings.TrimSpace(src), "/dev/") {
			disk = strings.TrimPrefix(strings.TrimSpace(src), "/dev/")
		}
	}
	out, err := run("lsblk", "-J", "-l", "-o", "NAME,PATH,FSTYPE,LABEL,PARTTYPE,PKNAME")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+strings.TrimSpace(out))
		return 1
	}
	part, err := pickESP(out, disk)
	if err != nil {
		fmt.Fprintln(os.Stderr, "esp: "+err.Error())
		return 0 // a computer without one (BIOS start) is not an error
	}
	if err := os.MkdirAll(espMount, 0o700); err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return 1
	}
	// Root only, nothing runs from it; fwupd writes its loader and capsules.
	if out, err := run("mount", "-t", "vfat", "-o", "umask=0077,nosuid,nodev,noexec", part, espMount); err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+strings.TrimSpace(out))
		return 1
	}
	return 0
}
