#!/bin/sh
# Usage: bin_vectors.sh <image.bin> <sp-min> <sp-max> <flash-min> <flash-max>
# A raw Cortex-M flash image starts with its vector table: word 0 is the initial stack
# pointer (inside SRAM), word 1 the reset handler (a Thumb address, odd, inside flash).
set -eu
img=$1 sp_min=$(($2)) sp_max=$(($3)) fl_min=$(($4)) fl_max=$(($5))
[ -s "$img" ] || { echo "FAIL: $img is missing or empty"; exit 1; }
word() { od -An -tu4 -j "$1" -N4 "$img" | tr -d ' '; }
sp=$(word 0) reset=$(word 4)
printf 'sp=0x%08x reset=0x%08x\n' "$sp" "$reset"
[ "$sp" -gt "$sp_min" ] && [ "$sp" -le "$sp_max" ] || { echo "FAIL: initial SP outside SRAM"; exit 1; }
[ $((reset % 2)) -eq 1 ] || { echo "FAIL: reset handler is not a Thumb address"; exit 1; }
[ "$reset" -ge "$fl_min" ] && [ "$reset" -lt "$fl_max" ] || { echo "FAIL: reset handler outside flash"; exit 1; }
echo "ok: $img starts with a valid vector table"
