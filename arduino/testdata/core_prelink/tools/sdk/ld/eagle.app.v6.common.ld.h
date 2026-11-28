/* Linker Script for the common sections */
MEMORY
{
  iram1_0_seg :                         org = 0x40100000, len = MMU_IRAM_SIZE
}

PHDRS
{
  irom0_0_phdr PT_LOAD;
}

#include "eagle.app.v6.common.ld.vtables.h"

INCLUDE "../ld/eagle.rom.addr.v6.ld"
