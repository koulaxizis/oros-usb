package main

// Install next to Windows (K8, Chris 2026-12-14). orOS never shrinks or
// moves a partition: the person makes room in Windows first (Disk
// Management › Shrink volume), and the installer puts its partitions in
// the largest free area of a GPT disk, leaving every other partition as
// it is.
//
//   - Only GPT (UEFI) disks; the table is read before and after, and the
//     partitions that were there must be exactly the same afterwards.
//   - The new partitions are appended (sfdisk --append, no wipe), the
//     first one a second EFI system partition with orOS's boot files, so
//     Windows' own one is not touched.
//   - A UEFI boot entry "orOS" goes first in the boot order (efibootmgr),
//     and orOS's boot menu shows for 5 seconds with "Windows" at the end
//     (it starts Windows Boot Manager from Windows' own partition). The
//     computer's own boot menu still lists Windows Boot Manager.
//   - BitLocker: the boot order change can make Windows ask once for
//     its recovery key; the panel says so before.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// besideMin is the least free space orOS goes into (4 GB of boot files,
// the rest for the home folder).
const besideMin int64 = 24e9

// Partition types Windows makes (basic data, Microsoft reserved).
var windowsTypes = map[string]bool{
	"EBD0A0A2-B9E5-4433-87C0-68B6B72699C7": true,
	"E3C9E316-0B5C-4DB8-817D-F92DF00215AE": true,
}

type gptPart struct {
	Node  string `json:"node"`
	Start int64  `json:"start"`
	Size  int64  `json:"size"`
	Type  string `json:"type"`
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
}

type gptTable struct {
	Label      string    `json:"label"`
	SectorSize int64     `json:"sectorsize"`
	LastLBA    int64     `json:"lastlba"`
	Partitions []gptPart `json:"partitions"`
}

var sfdiskRun = func(args ...string) (string, error) { return run("sfdisk", args...) }

func readTable(disk string) (gptTable, error) {
	out, err := sfdiskRun("-J", disk)
	if err != nil {
		return gptTable{}, cmdErr("sfdisk", out, err)
	}
	var t struct {
		PT gptTable `json:"partitiontable"`
	}
	if err := json.Unmarshal([]byte(out), &t); err != nil {
		return gptTable{}, err
	}
	if t.PT.SectorSize == 0 {
		t.PT.SectorSize = 512
	}
	return t.PT, nil
}

// freeAreas lists the unpartitioned areas (start, sectors).
func freeAreas(disk string) ([][2]int64, error) {
	out, err := sfdiskRun("-F", "-q", disk)
	if err != nil {
		return nil, cmdErr("sfdisk", out, err)
	}
	var areas [][2]int64
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		a, e1 := strconv.ParseInt(f[0], 10, 64)
		n, e2 := strconv.ParseInt(f[2], 10, 64)
		if e1 == nil && e2 == nil && n > 0 {
			areas = append(areas, [2]int64{a, n})
		}
	}
	return areas, nil
}

// besideSpace says how much free space orOS could go into next to
// what is on the disk (the largest area, in bytes) and whether Windows is
// there. Zero when the disk is not GPT or has no partitions.
func besideSpace(disk string) (free int64, windows bool) {
	t, err := readTable(disk)
	if err != nil || t.Label != "gpt" || len(t.Partitions) == 0 {
		return 0, false
	}
	for _, p := range t.Partitions {
		windows = windows || windowsTypes[strings.ToUpper(p.Type)]
	}
	areas, err := freeAreas(disk)
	if err != nil {
		return 0, windows
	}
	for _, a := range areas {
		if b := a[1] * t.SectorSize; b > free {
			free = b
		}
	}
	return free, windows
}

// besidePartitions appends orOS's partitions in the largest free area and
// returns them (start, sectors in 512-byte units as partitions() gives)
// and the EFI partition's number.
func besidePartitions(disk string, espMiB int64, encrypted bool) ([][2]int64, int, error) {
	before, err := readTable(disk)
	if err != nil {
		return nil, 0, err
	}
	if before.Label != "gpt" {
		return nil, 0, errors.New("installing next to another system needs a GPT (UEFI) disk")
	}
	areas, err := freeAreas(disk)
	if err != nil {
		return nil, 0, err
	}
	var area [2]int64
	for _, a := range areas {
		if a[1] > area[1] {
			area = a
		}
	}
	ss := before.SectorSize
	if area[1]*ss < besideMin {
		return nil, 0, fmt.Errorf("not enough free space: make at least %d GB free in Windows (Disk Management › Shrink volume)", besideMin/1e9)
	}
	// Start on a 1 MiB boundary inside the area.
	align := (1 << 20) / ss
	start := (area[0] + align - 1) / align * align
	table := fmt.Sprintf("start=%d, size=%dMiB, type=U, name=orOS\n", start, espMiB)
	n := 2
	if encrypted {
		table += fmt.Sprintf("size=%dMiB, type=L, name=orOS-system\n", sysMiB)
		n = 3
	}
	used := espMiB
	if encrypted {
		used += sysMiB
	}
	data := area[0] + area[1] - start - (used<<20)/ss
	table += fmt.Sprintf("size=%d, type=L, name=orOS-data\n", data)
	cmd := exec.Command("sfdisk", "--append", "--no-reread", "--no-tell-kernel", disk)
	cmd.Stdin = strings.NewReader(table)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, 0, cmdErr("sfdisk", string(out), err)
	}
	after, err := readTable(disk)
	if err != nil {
		return nil, 0, err
	}
	// Every partition that was there is still exactly there.
	old := map[string]gptPart{}
	for _, p := range before.Partitions {
		old[p.UUID] = p
	}
	var added []gptPart
	for _, p := range after.Partitions {
		if o, ok := old[p.UUID]; ok {
			if o != p {
				return nil, 0, fmt.Errorf("partition %s changed", p.Node)
			}
			delete(old, p.UUID)
			continue
		}
		added = append(added, p)
	}
	if len(old) != 0 || len(added) != n {
		return nil, 0, fmt.Errorf("the partition table is not as expected (%d new)", len(added))
	}
	var parts [][2]int64
	for _, p := range added {
		if p.Start < area[0] || p.Start+p.Size > area[0]+area[1] {
			return nil, 0, errors.New("a new partition is outside the free space")
		}
		parts = append(parts, [2]int64{p.Start * ss / 512, p.Size * ss / 512})
	}
	espNum := partNumber(added[0].Node)
	if !strings.EqualFold(added[0].Type, "C12A7328-F81F-11D2-BA4B-00A0C93EC93B") || espNum == 0 {
		return nil, 0, errors.New("the new boot partition is not as expected")
	}
	if _, err := os.Stat("/sys/block"); err == nil {
		_, _ = run("partx", "-a", disk) // let the kernel see the new ones; Windows' stay as they are
	}
	return parts, espNum, nil
}

// partNumber is the trailing number of "sda5" or "nvme0n1p5".
func partNumber(node string) int {
	i := len(node)
	for i > 0 && node[i-1] >= '0' && node[i-1] <= '9' {
		i--
	}
	n, _ := strconv.Atoi(node[i:])
	return n
}

// windowsMenu is added at the end of the installed boot menu: it shows,
// and Windows is the last entry.
const windowsMenu = `
# orOS next to Windows (oros-system beside.go): the menu shows for 5
# seconds, orOS first, Windows last.
set timeout_style=menu
set timeout=5
menuentry "Windows" {
	insmod part_gpt
	insmod fat
	insmod chain
	search --no-floppy --file --set=root /EFI/Microsoft/Boot/bootmgfw.efi
	chainloader /EFI/Microsoft/Boot/bootmgfw.efi
}
`

func addWindowsMenu(esp string) error {
	f := findFold(esp, "boot/grub/grub.cfg")
	if f == "" {
		return errors.New("no boot menu found to add Windows to")
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	if strings.Contains(string(b), `menuentry "Windows"`) {
		return nil
	}
	return os.WriteFile(f, append(b, windowsMenu...), 0o644)
}

type besideInfo struct {
	Beside  int64 `json:"beside"`
	Windows bool  `json:"windows"`
}

var diskNameRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,31}$`)

// addBeside fills each disk's free space next to Windows. Reading a
// disk's partition table needs root: the panel's host asks oros-system
// through sudo (allowed for it alone), as root it reads them itself.
func addBeside(disks []disk) {
	var names []string
	for _, d := range disks {
		names = append(names, d.Name)
	}
	var info map[string]besideInfo
	if os.Geteuid() == 0 {
		info = besideList(names)
	} else {
		out, err := exec.Command("sudo", append([]string{"-n", "/opt/oros/oros-system", "beside", "--list"}, names...)...).Output()
		if err != nil || json.Unmarshal(out, &info) != nil {
			return
		}
	}
	for i := range disks {
		if b, ok := info[disks[i].Name]; ok {
			disks[i].Beside, disks[i].Windows = b.Beside, b.Windows
		}
	}
}

func besideList(names []string) map[string]besideInfo {
	out := map[string]besideInfo{}
	for _, n := range names {
		if diskNameRe.MatchString(n) {
			b, w := besideSpace("/dev/" + n)
			out[n] = besideInfo{b, w}
		}
	}
	return out
}

// besideMain: "oros-system beside --list sda nvme0n1" prints each disk's
// free space next to what is there (root; it only reads).
func besideMain(args []string) int {
	if len(args) < 1 || args[0] != "--list" {
		fmt.Fprintln(os.Stderr, "usage: oros-system beside --list DISK...")
		return 2
	}
	b, _ := json.Marshal(besideList(args[1:]))
	fmt.Println(string(b))
	return 0
}
