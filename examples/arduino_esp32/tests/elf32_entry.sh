#!/bin/sh
# Usage: elf32_entry.sh <file>   — a 32-bit little-endian ELF executable with a non-zero entry point.
set -eu
file=$1
set -- $(od -An -tu1 -j4 -N2 "$file")
[ "$1" = 1 ] && [ "$2" = 1 ] || { echo "not ELF32 little-endian: $file"; exit 1; }
set -- $(od -An -tu1 -j16 -N2 "$file")
[ "$1" = 2 ] || { echo "e_type is $1, expected 2 (executable): $file"; exit 1; }
set -- $(od -An -tu1 -j24 -N4 "$file")
entry=$(( $1 + 256 * $2 + 65536 * $3 + 16777216 * $4 ))
[ "$entry" -ne 0 ] || { echo "e_entry is 0: $file"; exit 1; }
printf 'ok: %s entry 0x%08x\n' "$file" "$entry"
