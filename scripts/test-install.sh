#!/usr/bin/env bash
# Installs orOS from the ISO onto an empty disk image with oros-system (as
# the System button does from a stick), then boots that disk alone with
# UEFI Secure Boot and checks that orOS runs and the copied data is there.
# With OROS_TEST_PASSPHRASE the install encrypts the data (--encrypt) and
# the boot asks for the passphrase (test-boot.sh).
#   sudo scripts/test-install.sh out/orOS-USB-x.iso test-out/install
set -euo pipefail

ISO="$1"
OUT="${2:-test-out/install}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/config/includes.chroot/opt/oros/oros-system"
mkdir -p "$OUT"

MNT="$(mktemp -d)"
mount -o loop,ro "$ISO" "$MNT"
# A home folder like the stick's, with a file that must survive the move.
HOMES="$(mktemp -d)"
mkdir -p "$HOMES/oros/oros/data"
echo kept > "$HOMES/oros/oros/data/install-marker"
chown -R 1000:1000 "$HOMES/oros"

rm -f "$OUT/disk.img"
if [ -n "${OROS_TEST_BESIDE:-}" ]; then
	# K8: a disk like a Windows computer's (EFI, Microsoft reserved, a
	# Windows partition full of data, recovery at the end) with free
	# space in the middle; orOS goes there and nothing else changes.
	truncate -s 40G "$OUT/disk.img"
	sfdisk -q "$OUT/disk.img" <<'TABLE'
label: gpt
size=100MiB, type=U, name="EFI system partition"
size=16MiB, type=E3C9E316-0B5C-4DB8-817D-F92DF00215AE, name="Microsoft reserved partition"
size=8GiB, type=EBD0A0A2-B9E5-4433-87C0-68B6B72699C7, name="Basic data partition"
start=38GiB, size=1GiB, type=DE94BBA4-06D1-4D40-A16A-BFD50179D6AC, name="Recovery"
TABLE
	WINESP="$(losetup -f --show -o $((2048*512)) --sizelimit $((100*1024*1024)) "$OUT/disk.img")"
	mkfs.vfat -F 32 -n SYSTEM "$WINESP" >/dev/null
	WM="$(mktemp -d)"; mount "$WINESP" "$WM"
	mkdir -p "$WM/EFI/Microsoft/Boot"; echo "not really Windows" > "$WM/EFI/Microsoft/Boot/bootmgfw.efi"
	umount "$WM"; losetup -d "$WINESP"
	# The Windows partition: random data, checked after the install.
	START3="$(sfdisk -J "$OUT/disk.img" | jq -r '.partitiontable.partitions[2].start')"
	dd if=/dev/urandom of="$OUT/disk.img" bs=1M count=64 seek=$((START3*512/1048576)) conv=notrunc status=none
	before_table="$(sfdisk -J "$OUT/disk.img" | jq -c '.partitiontable.partitions')"
	# Windows' partitions themselves: from 1 MiB (the GPT entries before
	# it gain orOS's two partitions) to the end of the Windows partition,
	# and the recovery partition at 38 GiB.
	win_hash() { { dd if="$OUT/disk.img" bs=1M skip=1 count=8308 status=none; dd if="$OUT/disk.img" bs=1M skip=38912 count=1024 status=none; } | sha256sum; }
	before_win="$(win_hash)"
	"$BIN" install --beside --disk "$OUT/disk.img" --medium "$MNT" --home "$HOMES/oros" --progress "$OUT/install.json" --yes
	after_win="$(win_hash)"
	[ "$before_win" = "$after_win" ] || { echo "the Windows partitions changed" >&2; exit 1; }
	# Every partition that was there is exactly the same (by UUID), none
	# is gone, and two are new.
	sfdisk -J "$OUT/disk.img" | jq -e --argjson before "$before_table" '
		.partitiontable.partitions as $after
		| ($before | map({key: .uuid, value: .}) | from_entries) as $old
		| ([$after[] | select($old[.uuid] != null) | . == $old[.uuid]] | all)
		and ([$after[] | select($old[.uuid] != null)] | length) == ($before | length)
		and ($after | length) == ($before | length) + 2' >/dev/null || { echo "the partition table changed beyond the two new partitions" >&2; exit 1; }
	echo "table ok: $(sfdisk -J "$OUT/disk.img" | jq -c '[.partitiontable.partitions[].name]')"
	LOOPESP="$(sfdisk -J "$OUT/disk.img" | jq -r '[.partitiontable.partitions[] | select(.name == "orOS")][0] | "\(.start) \(.size)"')"
	set -- $LOOPESP
	OE="$(losetup -f --show -o $(($1*512)) --sizelimit $(($2*512)) "$OUT/disk.img")"
	OM="$(mktemp -d)"; mount -o ro "$OE" "$OM"
	grep -q 'menuentry "Windows"' "$OM/boot/grub/grub.cfg" || { echo "no Windows entry in the boot menu" >&2; exit 1; }
	umount "$OM"; losetup -d "$OE"
elif [ -n "${OROS_TEST_PASSPHRASE:-}" ]; then
	# shellcheck source=test-data.sh
	. "$ROOT/scripts/test-data.sh"
	test_dm_prepare
	truncate -s 16G "$OUT/disk.img"
	printf '%s\n' "$OROS_TEST_PASSPHRASE" | OROS_LUKS_TEST=1 "$BIN" install --encrypt --disk "$OUT/disk.img" --medium "$MNT" --home "$HOMES/oros" --progress "$OUT/install.json" --yes
else
	truncate -s 10G "$OUT/disk.img"
	"$BIN" install --disk "$OUT/disk.img" --medium "$MNT" --home "$HOMES/oros" --progress "$OUT/install.json" --yes
fi
umount "$MNT"
sfdisk -l "$OUT/disk.img"

DISK="$OUT/disk.img" MARKER=install-marker "$ROOT/scripts/test-boot.sh" "$ISO" "$OUT"
rm -f "$OUT/disk.img"
