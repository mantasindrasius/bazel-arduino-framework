#!/bin/sh
# Usage: elf_symbols.sh <file> <symbol>...   — every symbol name is in the ELF (its string table).
set -eu
file=$1; shift
for symbol in "$@"; do
  grep -a -q -E "(^|[^A-Za-z0-9_])$symbol([^A-Za-z0-9_]|$)" "$file" || { echo "symbol '$symbol' not found in $file"; exit 1; }
done
echo "ok: $file has $*"
