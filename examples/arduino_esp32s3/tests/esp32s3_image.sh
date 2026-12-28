#!/bin/sh
# Usage: esp32s3_image.sh <esp_image.sh> <image> <image-offset>... [--partitions <offset>]
# Every <image-offset> holds an ESP32-S3 application image: the chip id in its extended header
# (bytes 12..13, little-endian) is 9 (esptool's ESP32-S3), and the structure and checksum pass
# esp_image.sh (an ESP32-family layout, so it is checked as `esp32`). With --partitions, the
# partition table magic (0xaa 0x50) sits at that offset.
set -eu
checker=$1 file=$2; shift 2
while [ $# -gt 0 ]; do
  if [ "$1" = "--partitions" ]; then
    magic=$(od -An -tx1 -j "$(printf '%d' "$2")" -N 2 "$file" | tr -d ' \n')
    [ "$magic" = "aa50" ] || { echo "no partition table at $2 of $file (magic $magic)"; exit 1; }
    echo "ok: partition table at $2"
    shift 2
    continue
  fi
  chip_id=$(od -An -v -tx1 -j "$(( $(printf '%d' "$1") + 12 ))" -N 2 "$file" | tr -d ' \n')
  [ "$chip_id" = "0900" ] || { echo "image at $1 of $file has chip id bytes $chip_id, want 0900 (ESP32-S3 = 9, little-endian)"; exit 1; }
  sh "$checker" "$file" esp32 "$1"
  shift
done
