#!/bin/sh
# Usage: esp32_layout.sh <merged image> <boot_app0.bin>
# Classic ESP32 flash layout of a merged arduino-esp32 image:
#   0x1000  second-stage bootloader (ESP image, magic 0xE9)
#   0x8000  partition table (first entry magic 0xAA 0x50)
#   0xe000  boot_app0 (otadata, byte-for-byte the core's boot_app0.bin)
#   0x10000 application (ESP image, magic 0xE9)
set -eu
img=$1 boot_app0=$2
byte() { od -An -tx1 -j "$(printf '%d' "$2")" -N "${3:-1}" "$1" | tr -d ' \n'; }
[ "$(byte "$img" 0x1000)" = "e9" ] || { echo "no bootloader image at 0x1000"; exit 1; }
[ "$(byte "$img" 0x8000 2)" = "aa50" ] || { echo "no partition table at 0x8000"; exit 1; }
[ "$(byte "$img" 0x10000)" = "e9" ] || { echo "no application image at 0x10000"; exit 1; }
n=$(wc -c < "$boot_app0" | tr -d ' ')
[ "$(od -An -v -tx1 -j "$(printf '%d' 0xe000)" -N "$n" "$img" | tr -d ' \n')" = "$(od -An -v -tx1 "$boot_app0" | tr -d ' \n')" ] \
  || { echo "boot_app0 is not at 0xe000"; exit 1; }
echo "ok: $img has bootloader@0x1000, partitions@0x8000, boot_app0@0xe000, app@0x10000"
