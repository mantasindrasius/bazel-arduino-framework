#!/bin/sh
# Usage: elf_symbols.sh <file> <symbol>...
# Every symbol is DEFINED in the ELF's symbol table (.symtab, section index not SHN_UNDEF).
# Reads the section headers and the symbol table directly (ELF32 and ELF64, little-endian),
# so C++ names must be given mangled (for example _Z5setupv).
set -eu
file=$1; shift
od -An -v -tu1 "$file" | awk -v wanted="$*" -v file="$file" '
  { for (i = 1; i <= NF; i++) b[n++] = $i }
  function u16(o) { return b[o] + 256 * b[o + 1] }
  function u32(o) { return b[o] + 256 * b[o + 1] + 65536 * b[o + 2] + 16777216 * b[o + 3] }
  function word(o) { return class == 1 ? u32(o) : u32(o) + 4294967296 * u32(o + 4) }
  function str(o,   s) { s = ""; while (b[o] != 0) s = s sprintf("%c", b[o++]); return s }
  END {
    if (b[0] != 127 || b[1] != 69 || b[2] != 76 || b[3] != 70) { print "not an ELF file: " file; exit 1 }
    class = b[4]
    if (b[5] != 1) { print "not little-endian: " file; exit 1 }
    if (class == 1) { shoff = u32(32); shentsize = u16(46); shnum = u16(48) }
    else            { shoff = word(40); shentsize = u16(58); shnum = u16(60) }
    found_symtab = 0
    for (i = 0; i < shnum; i++) {
      sh = shoff + i * shentsize
      if (u32(sh + 4) != 2) continue                      # SHT_SYMTAB
      found_symtab = 1
      if (class == 1) { off = u32(sh + 16); size = u32(sh + 20); link = u32(sh + 24); ent = u32(sh + 36) }
      else            { off = word(sh + 24); size = word(sh + 32); link = u32(sh + 40); ent = word(sh + 56) }
      lsh = shoff + link * shentsize
      stroff = class == 1 ? u32(lsh + 16) : word(lsh + 24)
      for (j = 1; j < size / ent; j++) {
        s = off + j * ent
        shndx = class == 1 ? u16(s + 14) : u16(s + 6)
        if (shndx != 0) defined[str(stroff + u32(s))] = 1
      }
    }
    if (!found_symtab) { print "no symbol table (stripped?): " file; exit 1 }
    count = split(wanted, names, " "); missing = ""
    for (k = 1; k <= count; k++) if (!(names[k] in defined)) missing = missing " " names[k]
    if (missing != "") { print "not defined in " file ":" missing; exit 1 }
    print "ok: " file " defines " wanted
  }'
