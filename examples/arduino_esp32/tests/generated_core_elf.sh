#!/bin/sh
# Usage: generated_core_elf.sh <elf_machine.sh> <elf_symbols.sh> <elf> <symbol>...
# The ELF built against the GENERATED core BUILD file: an Xtensa ELF (e_machine 94)
# that defines the sketch's entry points, like the hand-written core's does.
set -eu
machine_sh=$1; symbols_sh=$2; file=$3; shift 3
"$machine_sh" "$file" 94
"$symbols_sh" "$file" "$@"
