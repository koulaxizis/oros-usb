#!/usr/bin/env bash
# Builds the orOS USB image. Run as root on Debian 13 (or in a privileged
# debian:trixie container) with live-build, golang-go, git, curl, gnupg, jq and unzip installed.
#   scripts/build.sh [version]   ->  out/orOS-USB-<version>.iso
#                                    out/orOS-USB-<version>-sources.txt, -packages.txt
set -euo pipefail

VERSION="${1:-0.0.0-dev}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
OPT="$ROOT/config/includes.chroot/opt/oros"
cd "$ROOT"
# Debian's golang-go is older than the toolchain pinned in system/go.mod;
# Go downloads the pinned, checksum-verified toolchain on first use.
export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.11}"

echo "== orOS web app"
git clone -q --depth 1 https://github.com/koulaxizis/oros "$WORK/oros"
rm -rf "$OPT" && mkdir -p "$OPT/app"
(cd "$WORK/oros" && tar --exclude=./.git --exclude=./.github --exclude=./android \
	--exclude=./relay --exclude=./extension --exclude=./tests -cf - .) | tar -xf - -C "$OPT/app"
echo "$VERSION $(git -C "$WORK/oros" rev-parse --short HEAD)" > "$OPT/app/.oros-build"
# The launcher's automatic update compares this commit with orOS main, so
# a stick whose image is current downloads nothing.
git -C "$WORK/oros" rev-parse HEAD > "$OPT/app/.oros-commit"
OROS_COMMIT="$(git -C "$WORK/oros" rev-parse HEAD)"

echo "== launcher from oros-portable"
git clone -q --depth 1 https://github.com/koulaxizis/oros-portable "$WORK/portable"
(cd "$WORK/portable/launcher" && CGO_ENABLED=0 go build -trimpath \
	-ldflags "-s -w -X main.version=usb-$VERSION" -o "$OPT/oros-portable" .)
PORTABLE_COMMIT="$(git -C "$WORK/portable" rev-parse HEAD)"

echo "== Tor Browser signing key (the Tor button checks downloads with it)"
scripts/tor-key.sh "$OPT/tor-browser-developers.gpg"

echo "== Claude desktop repository key (the Claude desktop button checks downloads with it)"
scripts/claude-key.sh "$OPT/claude-desktop.gpg"

echo "== Ollama release for the local AI button (downloaded on first use)"
scripts/ollama.sh "$OPT/ollama.json"

echo "== Spell-check dictionaries (Greek, German, US English)"
scripts/dicts.sh "$OPT/dictionaries"

echo "== uBlock Origin Lite for the Internet window"
scripts/ubol.sh "$OPT/ubol"

echo "== orOS add-on (Passwords fill and save in the Internet window)"
scripts/addon.sh "$WORK/oros/extension" "$OPT/addon"

echo "== orOS Bridge (plugins and the sound card for Studio)"
# Built from its main branch like the launcher; no tests or ASIO module here.
# Its own third-party sources (VST 3 SDK, CLAP, nlohmann/json, miniaudio)
# are pinned in its CMakeLists.txt and listed in its THIRD_PARTY.md.
git clone -q --depth 1 https://github.com/koulaxizis/oros-bridge "$WORK/bridge"
cmake -S "$WORK/bridge" -B "$WORK/bridge/build" -DCMAKE_BUILD_TYPE=Release \
	-DOROS_BRIDGE_TESTS=OFF -DOROS_BRIDGE_ASIO=OFF > "$WORK/bridge-cmake.log"
cmake --build "$WORK/bridge/build" --parallel "$(nproc)" > "$WORK/bridge-build.log"
install -m 0755 "$WORK/bridge/build/oros-bridge" "$OPT/oros-bridge"
"$OPT/oros-bridge" --help | head -1
BRIDGE_COMMIT="$(git -C "$WORK/bridge" rev-parse HEAD)"

echo "== orOS Drive (folders and the orOS disk at ~/orOS, e.g. REAPER projects)"
# Its newest release, the Linux tarball checked against the release's
# SHA256SUMS.txt (as oros-portable's installers do). orOS Portable finds it
# at drive/linux/orosdrive; oros-kiosk starts it once it is set up.
mkdir -p "$WORK/drive"
curl -fsSL --retry 3 -o "$WORK/drive/SHA256SUMS.txt" https://github.com/koulaxizis/oros-drive/releases/latest/download/SHA256SUMS.txt
DRIVE_TGZ="$(tr -d '\r' < "$WORK/drive/SHA256SUMS.txt" | sed -n 's#^[0-9a-f]\{64\}  \./\(orosdrive-[0-9.]*-linux-amd64\.tar\.gz\)$#\1#p' | head -1)"
test -n "$DRIVE_TGZ"
DRIVE_VERSION="${DRIVE_TGZ#orosdrive-}"; DRIVE_VERSION="${DRIVE_VERSION%-linux-amd64.tar.gz}"
curl -fsSL --retry 3 -o "$WORK/drive/$DRIVE_TGZ" "https://github.com/koulaxizis/oros-drive/releases/download/v$DRIVE_VERSION/$DRIVE_TGZ"
(cd "$WORK/drive" && tr -d '\r' < SHA256SUMS.txt | sed 's#  \./#  #' | grep -E "  $DRIVE_TGZ\$" | sha256sum -c -)
tar -xzf "$WORK/drive/$DRIVE_TGZ" -C "$WORK/drive"
install -D -m 0755 "$WORK/drive/orosdrive-$DRIVE_VERSION/orosdrive" "$OPT/drive/linux/orosdrive"
"$OPT/drive/linux/orosdrive" version

echo "== system bridge and extension"
(cd system && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-s -w" -o "$OPT/oros-system" .)
rm -rf "$OPT/system-ext" && cp -a system/extension "$OPT/system-ext"
echo "$VERSION" > "$OPT/version"

echo "== software center: the catalog, Flathub and its filter (oros-system soft)"
# Only the catalog's apps can come from Flathub (flathub.filter); the
# catalog's add-ons and models are checked in CI (scripts/check-catalog.sh).
cp catalog/catalog.json "$OPT/catalog.json"
"$OPT/oros-system" soft --filter --catalog "$OPT/catalog.json" > "$OPT/flathub.filter"
grep -qx 'deny app/\*' "$OPT/flathub.filter"
curl -fsSL --retry 3 -o "$OPT/flathub.flatpakrepo" https://dl.flathub.org/repo/flathub.flatpakrepo
grep -qx 'Url=https://dl.flathub.org/repo/' "$OPT/flathub.flatpakrepo"
grep -q '^GPGKey=' "$OPT/flathub.flatpakrepo"
echo "flathub.flatpakrepo $(sha256sum "$OPT/flathub.flatpakrepo" | cut -d' ' -f1)"

echo "== software center: the tools that come as an archive (SC-4, oros-system soft)"
scripts/tools.sh "$OPT/tools.json" "$OPT/catalog.json"

echo "== boot menus: hidden, orOS starts by itself after 2 seconds"
# live-build's menus wait for a key forever; take its own templates and
# hide them: the screen stays on the orOS picture and Esc (or any key on
# BIOS) shows the menu with the fail-safe entries. GRUB for UEFI, isolinux
# for BIOS.
rm -rf config/bootloaders && mkdir -p config/bootloaders
cp -a /usr/share/live/build/bootloaders/grub-pc /usr/share/live/build/bootloaders/isolinux config/bootloaders/
printf '\nset default=0\nset timeout_style=hidden\nset timeout=2\n' >> config/bootloaders/grub-pc/config.cfg
sed -i 's/^timeout .*/timeout 20/' config/bootloaders/isolinux/isolinux.cfg
grep -q '^timeout 20' config/bootloaders/isolinux/isolinux.cfg
# GRUB's ${oros_gpu} (NVIDIA's options from /oros-system/gpu.cfg, below) on
# every live entry: in the templates, where live-build leaves it as it is.
T="$(grep -rl '@APPEND_LIVE@' config/bootloaders/grub-pc || true)"
[ -n "$T" ] || { echo "no @APPEND_LIVE@ in live-build's GRUB templates" >&2; exit 1; }
sed -i 's|@APPEND_LIVE@|@APPEND_LIVE@ ${oros_gpu}|g' $T
# vesamenu shows only its countdown line while hidden; draw it in no colour.
cat >> config/bootloaders/isolinux/isolinux.cfg <<'ISOLINUX'
menu hidden
menu color timeout_msg 0 #00000000 #00000000 none
menu color timeout 0 #00000000 #00000000 none
ISOLINUX
# System updates (oros-system update) put a newer system on the persistence
# partition with its own menu entries in /oros-system/boot.cfg; they come
# first. UEFI only (isolinux cannot read ext4); the stick's own system
# stays in the menu below them.
cat >> config/bootloaders/grub-pc/config.cfg <<'GRUB'

if regexp --set=1:orosdev '^\(?([^,)]+)' "$root"; then
	search --no-floppy --file --set=orosupd --hint="${orosdev}," /oros-system/boot.cfg
else
	search --no-floppy --file --set=orosupd /oros-system/boot.cfg
fi
# NVIDIA's own driver (oros-system nvidia): gpu.cfg sets ${oros_gpu}, which
# every entry adds to the kernel's options (nouveau off, NVIDIA's
# modesetting on). Without the file it stays empty.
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
# Studio's low latency (oros-system audio, System › Sound): audio.cfg adds
# the kernel's options (full preemption, threaded interrupts) to
# ${oros_gpu}, so every entry carries them, system updates included.
set orosaud=""
if regexp --set=1:orosdev '^\(?([^,)]+)' "$root"; then
	search --no-floppy --file --set=orosaud --hint="${orosdev}," /oros-system/audio.cfg
else
	search --no-floppy --file --set=orosaud /oros-system/audio.cfg
fi
if [ -n "$orosaud" ]; then
	source ($orosaud)/oros-system/audio.cfg
fi
if [ -n "$orosupd" ]; then
	source ($orosupd)/oros-system/boot.cfg
fi
GRUB
# orOS splash instead of Debian's (scripts/boot-art.py): Full HD for GRUB,
# which scales it to its screen, 640x480 for isolinux, which needs that.
find config/bootloaders -name 'splash.svg' -delete
cp assets/splash-hd.png config/bootloaders/grub-pc/splash.png
cp assets/splash.png config/bootloaders/isolinux/splash.png

echo "== live-build: system"
lb clean --purge
lb config
# lb build in its stages, so the licences and the source list of the
# finished system go into it and onto the stick before the image is made.
(lb bootstrap && lb chroot) 2>&1 | tee build.log

echo "== NVIDIA's driver as a separate download (scripts/nvidia-pack.sh)"
scripts/nvidia-pack.sh chroot "$VERSION" out chroot/opt/oros 2>&1 | tee -a build.log
test -s chroot/opt/oros/nvidia.json

echo "== initramfs: encrypted data (oros-unlock) and the boot screen's text"
# live-boot runs /scripts/live-realpremount before it looks for
# persistence; oros-unlock opens an encrypted data partition there.
grep -rqs 'live-realpremount' chroot/usr/lib/live/boot chroot/lib/live/boot ||
	{ echo "live-boot no longer runs /scripts/live-realpremount" >&2; exit 1; }
INITRD="$(ls chroot/boot/initrd.img-* | sort -V | tail -1)"
lsinitramfs "$INITRD" > "$WORK/initrd.txt"
for want in 'scripts/live-realpremount/oros-unlock$' '/cryptsetup$' '/blkid$' '/dm-crypt\.ko' 'plymouth/label' 'plymouth/two-step\.so$' 'themes/oros/entry\.png$' 'usr/local/sbin/oros-nouveau$' 'modprobe\.d/oros-nouveau\.conf$'; do
	grep -Eq "$want" "$WORK/initrd.txt" || { echo "initramfs lacks $want" >&2; exit 1; }
done

echo "== licences and sources"
# The licence texts of the parts built here (Go compiles the launcher and
# oros-system), the exact source of every package (SOURCES.txt), the
# credits and the written offer: in the system (/usr/share/doc/oros) and
# at the top of the stick, where Windows shows them too.
DOC=chroot/usr/share/doc/oros
cp LICENSE "$DOC/orOS-USB-MIT.txt"
cp "$OPT/app/LICENSE" "$DOC/orOS-MIT.txt"
cp "$WORK/portable/LICENSE" "$DOC/orOS-Portable-MIT.txt"
cp "$WORK/bridge/LICENSE" "$DOC/orOS-Bridge-MIT.txt"
cp "$WORK/bridge/THIRD_PARTY.md" "$DOC/orOS-Bridge-THIRD_PARTY.md"
cp "$WORK/drive/orosdrive-$DRIVE_VERSION/LICENSE" "$DOC/orOS-Drive-MIT.txt"
cp "$WORK/drive/orosdrive-$DRIVE_VERSION/THIRD-PARTY-NOTICES.txt" "$DOC/orOS-Drive-THIRD-PARTY-NOTICES.txt"
# Go's licence for the Go-built oros-system and launcher; Debian's golang-go
# has no GOROOT/LICENSE, so the text is kept in the repository.
cp licenses/Go-BSD.txt "$DOC/Go-BSD.txt"
# and those of the Go modules they are built with
for m in github.com/ProtonMail/go-crypto github.com/cloudflare/circl golang.org/x/crypto golang.org/x/sys github.com/klauspost/compress github.com/godbus/dbus/v5; do
  cp "$(cd system && go list -m -f '{{.Dir}}' "$m")/LICENSE" "$DOC/Go-modules-$(basename "${m%/v5}").txt"
done
for m in fyne.io/systray github.com/godbus/dbus/v5 github.com/ulikunitz/xz; do
  d="$(cd "$WORK/portable/launcher" && go list -m -f '{{.Dir}}' "$m" 2>/dev/null)" || continue
  if [ -f "$d/LICENSE" ]; then cp "$d/LICENSE" "$DOC/Go-modules-$(basename "${m%/v5}").txt"; fi
done
USB_COMMIT="$(git -C "$ROOT" rev-parse HEAD 2>/dev/null || echo "${GITHUB_SHA:-unknown}")"
scripts/sources-manifest.sh chroot "$DOC" "$VERSION" "$USB_COMMIT" "$OROS_COMMIT" "$PORTABLE_COMMIT" "$BRIDGE_COMMIT"
grep -Eq '^linux(-signed-amd64)? ' "$DOC/SOURCES.txt"
grep -q '^chromium ' "$DOC/SOURCES.txt"
rm -rf config/includes.binary && mkdir -p config/includes.binary
cp "$DOC/CREDITS.txt" "$DOC/WRITTEN-OFFER.txt" "$DOC/SOURCES.txt" config/includes.binary/

echo "== live-build: image"
lb binary 2>&1 | tee -a build.log
mkdir -p out
mv live-image-amd64.hybrid.iso "out/orOS-USB-$VERSION.iso"
cp "$DOC/SOURCES.txt" "out/orOS-USB-$VERSION-sources.txt"
cp "$DOC/packages.txt" "out/orOS-USB-$VERSION-packages.txt"
rm -rf "$WORK"
ls -lh out/
