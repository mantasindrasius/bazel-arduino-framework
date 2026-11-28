/* Flash Split for 4M chips */
MEMORY
{
  irom0_0_seg :                         org = 0x40201010, len = 0xfeff0
}

INCLUDE "local.eagle.app.v6.common.ld"
