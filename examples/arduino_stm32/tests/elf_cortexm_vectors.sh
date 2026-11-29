#!/bin/sh
# Usage: elf_cortexm_vectors.sh <file> <base> <ram-lo> <ram-hi>
# A Cortex-M ELF32 whose first PT_LOAD segment is loaded at <base> (the vector table), whose first
# word (the initial stack pointer) lies in [<ram-lo>, <ram-hi>] and whose second word (the reset
# vector) is a Thumb address (odd) inside the image.
set -eu
file=$1 base=$(($2)) lo=$(($3)) hi=$(($4))
od -An -v -tu1 "$file" | awk -v file="$file" -v base="$base" -v lo="$lo" -v hi="$hi" '
  { for (i = 1; i <= NF; i++) b[n++] = $i }
  function u16(o) { return b[o] + 256 * b[o + 1] }
  function u32(o) { return b[o] + 256 * b[o + 1] + 65536 * b[o + 2] + 16777216 * b[o + 3] }
  END {
    if (b[0] != 127 || b[1] != 69 || b[2] != 76 || b[3] != 70) { print "not an ELF file: " file; exit 1 }
    if (b[4] != 1 || b[5] != 1) { print "not ELF32 little-endian: " file; exit 1 }
    phoff = u32(28); phentsize = u16(42); phnum = u16(44)
    for (i = 0; i < phnum; i++) {
      p = phoff + i * phentsize
      if (u32(p) != 1 || u32(p + 16) == 0) continue     # PT_LOAD with file content
      off = u32(p + 4); paddr = u32(p + 12); size = u32(p + 16)
      if (paddr != base) { printf "first PT_LOAD is at 0x%08x, expected 0x%08x: %s\n", paddr, base, file; exit 1 }
      sp = u32(off); reset = u32(off + 4)
      if (sp < lo || sp > hi) { printf "initial SP 0x%08x is outside 0x%08x-0x%08x: %s\n", sp, lo, hi, file; exit 1 }
      if (reset % 2 != 1) { printf "reset vector 0x%08x is not a Thumb address: %s\n", reset, file; exit 1 }
      if (reset < base || reset >= base + 16777216) { printf "reset vector 0x%08x is outside the image: %s\n", reset, file; exit 1 }
      printf "ok: %s vectors at 0x%08x, SP 0x%08x, reset 0x%08x\n", file, base, sp, reset
      exit 0
    }
    print "no PT_LOAD segment with content: " file; exit 1
  }'
