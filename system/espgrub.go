package main

// ESP-GPU (2026-12-12): an orOS installed on a computer's disk starts from
// a copy of the stick's boot menu made when it was installed (FAT
// partition "OROS", boot/grub/config.cfg). System updates replace the
// system and boot.cfg, never that copy, so a computer installed before
// NVIDIA's driver came (wave G5) never reads /oros-system/gpu.cfg and its
// starts never get ${oros_gpu}. nvidiaMendBoot adds build.sh's gpu.cfg
// part to that copy, once, in front of the line that loads boot.cfg.

import (
	"errors"
	"os"
	"strings"
)

// espLabel is the installed disk's boot partition (install.go).
const espLabel = "OROS"

// espGpuBlock is the gpu.cfg part of scripts/build.sh's GRUB config.
const espGpuBlock = `# NVIDIA's own driver (oros-system nvidia): gpu.cfg sets ${oros_gpu}, which
# every entry adds to the kernel's options (nouveau off, NVIDIA's
# modesetting on). Without the file it stays empty. Added by
# oros-system nvidia to a boot menu installed before it came (ESP-GPU).
set oros_gpu=""
if regexp --set=1:orosdev '^\(?([^,)]+)' "$root"; then
	search --no-floppy --file --set=orosgpu --hint="${orosdev}," /oros-system/gpu.cfg
else
	search --no-floppy --file --set=orosgpu /oros-system/gpu.cfg
fi
# gpu.try is there while a start loads NVIDIA's driver: when that start
# hung, this one goes without (oros-system nvidia --boot then turns the
# driver off, NV-SAFE).
if [ -n "$orosgpu" ]; then
	if [ ! -f ($orosgpu)/oros-system/gpu.try ]; then
		source ($orosgpu)/oros-system/gpu.cfg
	fi
fi
`

const espUpdAnchor = `if [ -n "$orosupd" ]; then`

// mendGrubConfig adds espGpuBlock to a GRUB config that loads boot.cfg
// and does not read gpu.cfg yet. It changes nothing it does not know.
func mendGrubConfig(p string) (bool, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return false, err
	}
	s := string(b)
	if strings.Contains(s, "/oros-system/gpu.cfg") {
		return false, nil
	}
	if strings.Count(s, espUpdAnchor) != 1 || !strings.Contains(s, "/oros-system/boot.cfg") {
		return false, errors.New("not orOS's boot menu")
	}
	i := strings.Index(s, espUpdAnchor)
	s = s[:i] + espGpuBlock + s[i:]
	if err := os.WriteFile(p+".tmp", []byte(s), 0o644); err != nil {
		return false, err
	}
	return true, os.Rename(p+".tmp", p)
}

// espDevice finds the installed disk's boot partition next to the
// partition src (the slots' or the data's). A stick (ISO 9660) has none.
var espDevice = func(src string) string {
	disk, err := run("lsblk", "-nrpo", "PKNAME", src)
	disk = strings.TrimSpace(disk)
	if err != nil || disk == "" || strings.ContainsAny(disk, " \n") {
		return ""
	}
	out, err := run("lsblk", "-nrpo", "NAME,FSTYPE,LABEL,TYPE", disk)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) == 4 && f[1] == "vfat" && f[2] == espLabel && f[3] == "part" {
			return f[0]
		}
	}
	return ""
}

// mendEspGrub mends the installed boot menu of the disk target lives on.
// It says what it did, "" when there was nothing to do.
func mendEspGrub(target string) string {
	src := mountSource(target)
	if isMapper(src) {
		dev, err := sysPartition(src)
		if err != nil {
			return ""
		}
		src = dev
	}
	esp := espDevice(src)
	if esp == "" {
		return ""
	}
	dir, release, err := mountSys(esp)
	if err != nil {
		return "the boot partition: " + err.Error()
	}
	defer release()
	cfg := findFold(dir, "boot/grub/config.cfg")
	if cfg == "" {
		return ""
	}
	changed, err := mendGrubConfig(cfg)
	if err != nil {
		return "boot/grub/config.cfg: " + err.Error()
	}
	if changed {
		return "the installed boot menu now reads gpu.cfg"
	}
	return ""
}
